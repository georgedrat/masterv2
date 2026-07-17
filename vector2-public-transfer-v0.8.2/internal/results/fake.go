package results

import (
	"encoding/json"
	"fmt"
	"strconv"

	"vector2/internal/config"
	"vector2/internal/model"
)

// BuildFakeEvidence creates deterministic executor evidence from adapter-owned
// fixture configuration. Tool field names and status literals are not known by
// the engine.
func BuildFakeEvidence(compilation model.Compilation, adapter config.Adapter, fixtureID string) ([]byte, error) {
	scenario, err := resolveScenario(adapter, fixtureID)
	if err != nil {
		return nil, err
	}
	steps := []map[string]interface{}{}
	assertionNumber := 0
	assertionsBlocked := false
	for _, operation := range compilation.SemanticOps {
		generatedID := ""
		for _, trace := range compilation.Trace {
			if trace.OperationID == operation.ID && trace.TraceRole != "wrapper" {
				generatedID = trace.GeneratedID
				break
			}
		}
		if generatedID == "" {
			for _, trace := range compilation.Trace {
				if trace.OperationID == operation.ID {
					generatedID = trace.GeneratedID
					break
				}
			}
		}
		if generatedID == "" {
			continue
		}
		status := scenario.DefaultStatus
		message := scenario.DefaultMessage
		duration := scenario.DurationByKind[operation.Kind]
		if operation.Kind == "fixed_wait" {
			if parsed, err := strconv.Atoi(operation.Fields["duration_ms"]); err == nil {
				duration = parsed
			}
		}
		if operation.Kind == "display_assertion" {
			if assertionsBlocked {
				evidence := scenario.BlockedAssertion
				if evidence.Status != "" {
					status, message, duration = evidence.Status, evidence.Message, evidence.DurationMS
				}
			} else if assertionNumber < len(scenario.AssertionSequence) {
				evidence := scenario.AssertionSequence[assertionNumber]
				status, message, duration = evidence.Status, evidence.Message, evidence.DurationMS
			}
			assertionNumber++
			if containsStatus(scenario.AssertionStopStatuses, status) {
				assertionsBlocked = true
			}
		}
		steps = append(steps, map[string]interface{}{
			adapter.Results.IDField:       generatedID,
			adapter.Results.StatusField:   status,
			adapter.Results.DurationField: duration,
			adapter.Results.MessageField:  message,
		})
	}
	return json.MarshalIndent(map[string]interface{}{
		"execution":                "COMPLETE",
		"fixture":                  fixtureID,
		adapter.Results.Collection: steps,
	}, "", "  ")
}

func resolveScenario(adapter config.Adapter, fixtureID string) (config.FakeScenario, error) {
	if fixtureID != "" {
		if scenario, ok := adapter.FakeExecution.Scenarios[fixtureID]; ok {
			return scenario, nil
		}
		return config.FakeScenario{}, fmt.Errorf("adapter %s has no fake execution fixture %q", adapter.ID, fixtureID)
	}
	return config.FakeScenario{
		DefaultStatus:         adapter.FakeExecution.DefaultStatus,
		DefaultMessage:        adapter.FakeExecution.DefaultMessage,
		DurationByKind:        adapter.FakeExecution.DurationByKind,
		AssertionSequence:     adapter.FakeExecution.AssertionSequence,
		AssertionStopStatuses: adapter.FakeExecution.AssertionStopStatuses,
		BlockedAssertion:      adapter.FakeExecution.BlockedAssertion,
	}, nil
}

func containsStatus(statuses []string, target string) bool {
	for _, status := range statuses {
		if status == target {
			return true
		}
	}
	return false
}
