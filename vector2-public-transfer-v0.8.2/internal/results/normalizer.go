package results

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"vector2/internal/config"
	"vector2/internal/model"
)

const NormalizationID = "vector-results/v1"

// Normalize interprets immutable raw evidence through adapter configuration and
// maps it through the compilation trace to semantic operations and cards.
func Normalize(raw []byte, compilation model.Compilation, doc *model.TestDocument, adapter config.Adapter, cards config.CardCatalog, record model.RunRecord) (model.RunResult, error) {
	return NormalizeWithProcedures(raw, compilation, doc, adapter, cards, record, nil, nil)
}

func NormalizeWithProcedures(raw []byte, compilation model.Compilation, doc *model.TestDocument, adapter config.Adapter, cards config.CardCatalog, record model.RunRecord, procedures map[string]model.ProcedureDefinition, invocations []model.ProcedureInvocation) (model.RunResult, error) {
	var root map[string]interface{}
	if err := json.Unmarshal(raw, &root); err != nil {
		return model.RunResult{}, fmt.Errorf("parse raw result: %w", err)
	}
	collectionValue, exists := root[adapter.Results.Collection]
	if !exists {
		return model.RunResult{}, fmt.Errorf("raw result collection %q is missing", adapter.Results.Collection)
	}
	items, ok := collectionValue.([]interface{})
	if !ok {
		return model.RunResult{}, fmt.Errorf("raw result collection %q is not an array", adapter.Results.Collection)
	}

	physicalByID := map[string]model.PhysicalResult{}
	physical := make([]model.PhysicalResult, 0, len(items))
	for _, item := range items {
		rec, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		generatedID := stringValue(rec[adapter.Results.IDField])
		rawStatus := stringValue(rec[adapter.Results.StatusField])
		normalized := normalizeStatus(rawStatus, adapter.Results.StatusMap)
		result := model.PhysicalResult{GeneratedID: generatedID, RawStatus: rawStatus, Status: normalized, DurationMS: intValue(rec[adapter.Results.DurationField]), Message: stringValue(rec[adapter.Results.MessageField])}
		physical = append(physical, result)
		physicalByID[generatedID] = result
	}

	traceByOperation := map[string][]model.TraceRecord{}
	for _, trace := range compilation.Trace {
		if trace.OperationID != "" {
			traceByOperation[trace.OperationID] = append(traceByOperation[trace.OperationID], trace)
		}
	}
	operationResultsByCard := map[string][]model.OperationResult{}
	replay := []model.ReplayEvent{}
	sequence := 1
	for _, operation := range compilation.SemanticOps {
		operationResult := model.OperationResult{CardID: operation.CardID, CallCardID: operation.CallCardID, InvocationID: operation.InvocationID, OperationID: operation.ID, Kind: operation.Kind, Status: "UNKNOWN"}
		statuses := []string{}
		seen := map[string]bool{}
		for _, trace := range traceByOperation[operation.ID] {
			if seen[trace.GeneratedID] {
				continue
			}
			if evidence, exists := physicalByID[trace.GeneratedID]; exists {
				operationResult.Physical = append(operationResult.Physical, evidence)
				statuses = append(statuses, evidence.Status)
				seen[trace.GeneratedID] = true
			}
		}
		if len(statuses) > 0 {
			operationResult.Status = worstStatus(statuses, cards.StatusPrecedence)
		}
		if operation.Kind == "display_assertion" {
			operationResult.Expected = operation.Fields["expected"]
			if operationResult.Status == "PASS" {
				operationResult.Actual = operation.Fields["expected"]
				operationResult.ActualSource = "verified"
			} else {
				operationResult.Actual = "unknown"
				operationResult.ActualSource = "unknown"
			}
		}
		operationResultsByCard[operation.CardID] = append(operationResultsByCard[operation.CardID], operationResult)
		replay = append(replay, replayEvent(sequence, operation, operationResult))
		sequence++
	}

	cardNames := map[string]string{}
	rootTypes := map[string]string{}
	for _, card := range doc.Cards {
		cardNames[card.ID] = card.Name
		rootTypes[card.ID] = card.Type
	}
	for _, inv := range invocations {
		if proc, ok := procedures[inv.ProcedureID]; ok && proc.Document != nil {
			for i, effective := range inv.CardIDs {
				if i+1 < len(proc.Document.Cards) {
					cardNames[effective] = proc.Document.Cards[i+1].Name
				}
			}
		}
	}
	childResults := map[string]model.CardResult{}
	order := []string{}
	seenCards := map[string]bool{}
	for _, operation := range compilation.SemanticOps {
		if !seenCards[operation.CardID] {
			order = append(order, operation.CardID)
			seenCards[operation.CardID] = true
		}
		childResults[operation.CardID] = model.CardResult{CardID: operation.CardID, DefinitionID: operation.DefinitionCardID, CallCardID: operation.CallCardID, InvocationID: operation.InvocationID, CardName: cardNames[operation.CardID], Operations: operationResultsByCard[operation.CardID]}
	}
	for id, value := range childResults {
		statuses := []string{}
		for _, op := range value.Operations {
			statuses = append(statuses, op.Status)
		}
		value.Status = "UNKNOWN"
		if len(statuses) > 0 {
			value.Status = worstStatus(statuses, cards.StatusPrecedence)
		}
		childResults[id] = value
	}
	callResults := []model.CallResult{}
	callStatus := map[string]string{}
	for _, inv := range invocations {
		children := []model.CardResult{}
		statuses := []string{}
		for _, id := range inv.CardIDs {
			if result, ok := childResults[id]; ok {
				children = append(children, result)
				statuses = append(statuses, result.Status)
			}
		}
		status := "UNKNOWN"
		if len(statuses) > 0 {
			status = worstStatus(statuses, cards.StatusPrecedence)
		}
		callResults = append(callResults, model.CallResult{CallCardID: inv.CallCardID, InvocationID: inv.InvocationID, ProcedureID: inv.ProcedureID, Revision: inv.Revision, Status: status, Cards: children})
		callStatus[inv.CallCardID] = status
	}
	cardResults := []model.CardResult{}
	overallStatuses := []string{}
	for _, card := range doc.Cards {
		if card.Type == "test_definition" {
			continue
		}
		if card.Type == "call" {
			status := callStatus[card.ID]
			if status == "" {
				status = "UNKNOWN"
			}
			cardResults = append(cardResults, model.CardResult{CardID: card.ID, CardName: card.Name, Status: status})
			overallStatuses = append(overallStatuses, status)
			continue
		}
		if result, ok := childResults[card.ID]; ok {
			cardResults = append(cardResults, result)
			overallStatuses = append(overallStatuses, result.Status)
		}
	}
	overall := "UNKNOWN"
	if len(overallStatuses) > 0 {
		overall = worstStatus(overallStatuses, cards.StatusPrecedence)
	}
	record.ExecutionStatus = overall
	record.NormalizationID = NormalizationID
	return model.RunResult{
		RunID: record.RunID, Run: record, RawEvidence: string(raw), RawEvidenceHash: hashBytes(raw), Physical: physical,
		Cards: cardResults, Calls: callResults, Replay: replay, ExecutedAt: record.CompletedAt, ArtifactHash: compilation.ArtifactHash, OverallStatus: overall,
	}, nil
}

func replayEvent(sequence int, operation model.BoundOperation, result model.OperationResult) model.ReplayEvent {
	event := model.ReplayEvent{Sequence: sequence, CardID: operation.CardID, CallCardID: operation.CallCardID, InvocationID: operation.InvocationID, OperationID: operation.ID, Kind: operation.Kind, Status: result.Status, DurationMS: sumDuration(result.Physical), Reported: result.Status}
	switch operation.Kind {
	case "display_control":
		event.Label = "Command display control"
		event.Intended = fmt.Sprintf("Press %s on %s from %s", operation.Fields["control"], operation.Fields["display"], operation.Fields["screen"])
		event.Expected = operation.Binding["transition"]
		event.Actual = "unknown"
		event.ActualSource = "unknown"
	case "fixed_wait":
		event.Label = "Wait"
		event.Intended = operation.Fields["duration_ms"] + " ms"
	case "display_assertion":
		event.Label = "Verify display assertion"
		event.Intended = fmt.Sprintf("%s.%s %s %s", operation.Fields["display"], operation.Fields["element"], operation.Fields["operator"], operation.Fields["expected"])
		event.Expected, event.Actual, event.ActualSource = result.Expected, result.Actual, result.ActualSource
	case "annotation":
		event.Label = "Annotation"
		event.Intended = operation.Fields["content"]
	default:
		event.Label = strings.ReplaceAll(operation.Kind, "_", " ")
	}
	return event
}

func sumDuration(results []model.PhysicalResult) int {
	total := 0
	for _, r := range results {
		total += r.DurationMS
	}
	return total
}
func normalizeStatus(raw string, mapping map[string]string) string {
	if value := mapping[raw]; value != "" {
		return value
	}
	return "UNKNOWN"
}
func hashBytes(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
func worstStatus(statuses, precedence []string) string {
	rank := map[string]int{}
	for index, status := range precedence {
		rank[status] = index
	}
	worst := ""
	worstRank := -1
	for _, status := range statuses {
		value, exists := rank[status]
		if !exists {
			status = "UNKNOWN"
			value = rank[status]
		}
		if value > worstRank {
			worst, status, worstRank = status, status, value
		}
	}
	if worst == "" {
		return "UNKNOWN"
	}
	return worst
}
func stringValue(value interface{}) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}
func intValue(value interface{}) int {
	switch typed := value.(type) {
	case float64:
		return int(typed)
	case int:
		return typed
	case string:
		parsed, _ := strconv.Atoi(typed)
		return parsed
	default:
		return 0
	}
}
