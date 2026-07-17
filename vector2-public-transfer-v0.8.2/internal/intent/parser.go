package intent

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"vector2/internal/model"
)

var (
	cardHeader       = regexp.MustCompile(`^card\s+([^\s]+)\s+([^\s:]+):\s*$`)
	operationHeader  = regexp.MustCompile(`^\s{2}operation\s+([^\s]+)\s+([^\s:]+):\s*$`)
	annotationHeader = regexp.MustCompile(`^\s{2}annotation\s+([^\s:]+):\s*$`)
	initialHeader    = regexp.MustCompile(`^\s{2}initial_state\s+([^\s:]+):\s*$`)
	fieldLine        = regexp.MustCompile(`^(\s+)([A-Za-z0-9_.-]+):\s*(.*)$`)
	versionLine      = regexp.MustCompile(`^vector_intent_version:\s*(.+)$`)
)

type parseEntity struct {
	kind       string
	id         string
	startLine  int
	cardIndex  int
	opIndex    int
	annIndex   int
	stateIndex int
}

// Parse turns Vector Draft Syntax v0 into a semantic document while retaining
// source ranges for focused patches.
func Parse(text string) (*model.TestDocument, bool) {
	lines := splitLines(text)
	doc := &model.TestDocument{}
	valid := true
	seenIDs := map[string]int{}

	var currentCard *model.Card
	var entity *parseEntity

	closeEntity := func(endLine int) {
		if entity == nil {
			return
		}
		switch entity.kind {
		case "operation":
			doc.Cards[entity.cardIndex].Operations[entity.opIndex].Range.EndLine = endLine
		case "annotation":
			doc.Cards[entity.cardIndex].Annotations[entity.annIndex].Range.EndLine = endLine
		}
		entity = nil
	}
	closeCard := func(endLine int) {
		closeEntity(endLine)
		if currentCard != nil {
			currentCard.Range.EndLine = endLine
			currentCard = nil
		}
	}

	for i := 0; i < len(lines); i++ {
		lineNo := i + 1
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		if match := versionLine.FindStringSubmatch(trimmed); match != nil && len(doc.Cards) == 0 {
			doc.IntentVersion = strings.TrimSpace(match[1])
			continue
		}

		if match := cardHeader.FindStringSubmatch(trimmed); match != nil && !strings.HasPrefix(line, " ") {
			closeCard(lineNo - 1)
			card := model.Card{
				ID:     match[1],
				Type:   match[2],
				Fields: map[string]string{},
				Range:  model.SourceRange{StartLine: lineNo},
			}
			if previous, exists := seenIDs[card.ID]; exists {
				doc.Diagnostics = append(doc.Diagnostics, model.Diagnostic{Stage: "syntax", Severity: "error", Message: fmt.Sprintf("duplicate semantic id %q; first declared on line %d", card.ID, previous), EntityID: card.ID, Line: lineNo})
				valid = false
			} else {
				seenIDs[card.ID] = lineNo
			}
			doc.Cards = append(doc.Cards, card)
			currentCard = &doc.Cards[len(doc.Cards)-1]
			continue
		}

		if currentCard == nil {
			doc.Diagnostics = append(doc.Diagnostics, model.Diagnostic{Stage: "syntax", Severity: "error", Message: "content must be inside a card", Line: lineNo})
			valid = false
			continue
		}

		if match := operationHeader.FindStringSubmatch(line); match != nil {
			closeEntity(lineNo - 1)
			op := model.Operation{ID: match[1], Kind: match[2], Fields: map[string]string{}, Range: model.SourceRange{StartLine: lineNo}}
			if previous, exists := seenIDs[op.ID]; exists {
				doc.Diagnostics = append(doc.Diagnostics, model.Diagnostic{Stage: "syntax", Severity: "error", Message: fmt.Sprintf("duplicate semantic id %q; first declared on line %d", op.ID, previous), EntityID: op.ID, Line: lineNo})
				valid = false
			} else {
				seenIDs[op.ID] = lineNo
			}
			currentCard.Operations = append(currentCard.Operations, op)
			entity = &parseEntity{kind: "operation", id: op.ID, startLine: lineNo, cardIndex: len(doc.Cards) - 1, opIndex: len(currentCard.Operations) - 1}
			continue
		}

		if match := annotationHeader.FindStringSubmatch(line); match != nil {
			closeEntity(lineNo - 1)
			ann := model.Annotation{ID: match[1], Fields: map[string]string{}, Range: model.SourceRange{StartLine: lineNo}}
			if previous, exists := seenIDs[ann.ID]; exists {
				doc.Diagnostics = append(doc.Diagnostics, model.Diagnostic{Stage: "syntax", Severity: "error", Message: fmt.Sprintf("duplicate semantic id %q; first declared on line %d", ann.ID, previous), EntityID: ann.ID, Line: lineNo})
				valid = false
			} else {
				seenIDs[ann.ID] = lineNo
			}
			currentCard.Annotations = append(currentCard.Annotations, ann)
			entity = &parseEntity{kind: "annotation", id: ann.ID, startLine: lineNo, cardIndex: len(doc.Cards) - 1, annIndex: len(currentCard.Annotations) - 1}
			continue
		}

		if match := initialHeader.FindStringSubmatch(line); match != nil {
			closeEntity(lineNo - 1)
			state := model.StateDeclaration{DisplayID: match[1]}
			currentCard.InitialStates = append(currentCard.InitialStates, state)
			entity = &parseEntity{kind: "initial_state", id: match[1], startLine: lineNo, cardIndex: len(doc.Cards) - 1, stateIndex: len(currentCard.InitialStates) - 1}
			continue
		}

		match := fieldLine.FindStringSubmatch(line)
		if match == nil {
			doc.Diagnostics = append(doc.Diagnostics, model.Diagnostic{Stage: "syntax", Severity: "error", Message: "unrecognized intent syntax", EntityID: currentCard.ID, Line: lineNo})
			valid = false
			continue
		}

		indent := len(match[1])
		key := match[2]
		rawValue := match[3]
		expectedIndent := 2
		entityID := currentCard.ID
		if entity != nil {
			expectedIndent = 4
			entityID = entity.id
		}
		if indent != expectedIndent {
			doc.Diagnostics = append(doc.Diagnostics, model.Diagnostic{Stage: "syntax", Severity: "error", Message: fmt.Sprintf("expected %d spaces before field %q", expectedIndent, key), EntityID: entityID, Line: lineNo})
			valid = false
			continue
		}

		value, endLine, ok := parseValue(lines, i, indent, key, rawValue)
		if !ok {
			doc.Diagnostics = append(doc.Diagnostics, model.Diagnostic{Stage: "syntax", Severity: "error", Message: fmt.Sprintf("invalid or incomplete value for %q", key), EntityID: entityID, Line: lineNo})
			valid = false
			continue
		}
		doc.FieldSources = append(doc.FieldSources, model.FieldSource{EntityID: entityID, Field: key, Range: model.SourceRange{StartLine: lineNo, EndLine: endLine}})
		i = endLine - 1

		if entity == nil {
			currentCard.Fields[key] = value
			if key == "name" {
				currentCard.Name = value
			}
			continue
		}

		switch entity.kind {
		case "operation":
			op := &doc.Cards[entity.cardIndex].Operations[entity.opIndex]
			op.Fields[key] = value
			if key == "role" {
				op.Role = value
			}
		case "annotation":
			ann := &doc.Cards[entity.cardIndex].Annotations[entity.annIndex]
			ann.Fields[key] = value
			switch key {
			case "scope":
				ann.Scope = value
			case "target":
				ann.Target = value
			case "content":
				ann.Content = value
			}
		case "initial_state":
			state := &doc.Cards[entity.cardIndex].InitialStates[entity.stateIndex]
			switch key {
			case "screen":
				state.Screen = value
			case "knowledge":
				state.Knowledge = value
			default:
				doc.Diagnostics = append(doc.Diagnostics, model.Diagnostic{Stage: "semantic", Severity: "warning", Message: fmt.Sprintf("unknown initial-state field %q preserved in source", key), EntityID: entity.id, Line: lineNo})
			}
		}
	}

	closeCard(len(lines))
	if doc.IntentVersion == "" {
		doc.Diagnostics = append(doc.Diagnostics, model.Diagnostic{Stage: "syntax", Severity: "error", Message: "missing vector_intent_version", Line: 1})
		valid = false
	}
	if len(doc.Cards) == 0 {
		doc.Diagnostics = append(doc.Diagnostics, model.Diagnostic{Stage: "syntax", Severity: "error", Message: "document has no cards"})
		valid = false
	}
	return doc, valid
}

func parseValue(lines []string, startIndex, indent int, key, raw string) (string, int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == `"""` {
		var content []string
		for i := startIndex + 1; i < len(lines); i++ {
			if strings.TrimSpace(lines[i]) == `"""` {
				return strings.Join(content, "\n"), i + 1, true
			}
			line := lines[i]
			remove := indent
			if len(line) >= remove {
				line = line[remove:]
			}
			content = append(content, line)
		}
		return "", startIndex + 1, false
	}
	if raw == "" {
		return "", startIndex + 1, false
	}
	if strings.HasPrefix(raw, `"`) {
		var value string
		if err := json.Unmarshal([]byte(raw), &value); err != nil {
			return "", startIndex + 1, false
		}
		return value, startIndex + 1, true
	}
	if _, err := strconv.Atoi(raw); err == nil {
		return raw, startIndex + 1, true
	}
	return raw, startIndex + 1, true
}

func splitLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.Split(text, "\n")
}
