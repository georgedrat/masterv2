package intent

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"vector2/internal/model"
)

// OperationField preserves field order when inserting a new operation.
type OperationField struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	Multiline bool   `json:"multiline,omitempty"`
}

var operationIDSanitizer = regexp.MustCompile(`[^a-z0-9]+`)

// AddOperation inserts a new operation through a focused source edit.
// Supported positions are before_primary, after_primary, and end.
func AddOperation(text, cardID, kind, role, position string, fields []OperationField) (string, string, error) {
	doc, valid := Parse(text)
	if !valid {
		return text, "", fmt.Errorf("raw intent is currently unparseable; repair it before applying visual edits")
	}
	card := doc.FindCard(cardID)
	if card == nil {
		return text, "", fmt.Errorf("card %q was not found", cardID)
	}
	if kind == "" || role == "" {
		return text, "", fmt.Errorf("operation kind and role are required")
	}

	id := nextOperationID(doc, kind)
	block := renderOperationBlock(id, kind, role, fields)
	insertLine, err := operationInsertLine(card, position)
	if err != nil {
		return text, "", err
	}
	return insertLines(text, insertLine, block), id, nil
}

// DeleteOperation removes one operation block without rewriting unrelated source.
func DeleteOperation(text, operationID string) (string, error) {
	doc, valid := Parse(text)
	if !valid {
		return text, fmt.Errorf("raw intent is currently unparseable; repair it before applying visual edits")
	}
	_, operation := doc.FindOperation(operationID)
	if operation == nil {
		return text, fmt.Errorf("operation %q was not found", operationID)
	}
	if operation.Role == "primary_action" {
		return text, fmt.Errorf("the primary action cannot be removed")
	}
	return removeLineRange(text, operation.Range.StartLine, operation.Range.EndLine), nil
}

// RelocateOperation moves an operation to a semantic location and updates its role.
func RelocateOperation(text, operationID, role, position string) (string, error) {
	doc, valid := Parse(text)
	if !valid {
		return text, fmt.Errorf("raw intent is currently unparseable; repair it before applying visual edits")
	}
	card, operation := doc.FindOperation(operationID)
	if operation == nil || card == nil {
		return text, fmt.Errorf("operation %q was not found", operationID)
	}
	if operation.Role == "primary_action" {
		return text, fmt.Errorf("the primary action cannot be relocated")
	}

	lines := splitLines(text)
	blockLines := append([]string{}, lines[operation.Range.StartLine-1:operation.Range.EndLine]...)
	replaceRole(blockLines, role)
	without := removeLineRange(text, operation.Range.StartLine, operation.Range.EndLine)

	updated, valid := Parse(without)
	if !valid {
		return text, fmt.Errorf("unable to reparse intent while relocating %s", operationID)
	}
	updatedCard := updated.FindCard(card.ID)
	if updatedCard == nil {
		return text, fmt.Errorf("card %q was not found after relocation", card.ID)
	}
	insertLine, err := operationInsertLine(updatedCard, position)
	if err != nil {
		return text, err
	}
	return insertLines(without, insertLine, blockLines), nil
}

func replaceRole(lines []string, role string) {
	replacement := "    role: " + formatScalar("role", role)
	for index, line := range lines {
		if strings.HasPrefix(line, "    role:") {
			lines[index] = replacement
			return
		}
	}
	if len(lines) > 0 {
		lines = append(lines[:1], append([]string{replacement}, lines[1:]...)...)
	}
}

func nextOperationID(doc *model.TestDocument, kind string) string {
	base := strings.Trim(operationIDSanitizer.ReplaceAllString(strings.ToLower(kind), "-"), "-")
	if base == "" {
		base = "operation"
	}
	used := map[string]bool{}
	for _, card := range doc.Cards {
		for _, operation := range card.Operations {
			used[operation.ID] = true
		}
	}
	for number := 1; ; number++ {
		candidate := "op-" + base + "-" + strconv.Itoa(number)
		if !used[candidate] {
			return candidate
		}
	}
}

func operationInsertLine(card *model.Card, position string) (int, error) {
	primaryIndex := -1
	for index, operation := range card.Operations {
		if operation.Role == "primary_action" {
			primaryIndex = index
			break
		}
	}
	switch position {
	case "before_primary":
		if primaryIndex < 0 {
			return 0, fmt.Errorf("card %s has no primary action", card.ID)
		}
		return card.Operations[primaryIndex].Range.StartLine, nil
	case "after_primary":
		if primaryIndex < 0 {
			return 0, fmt.Errorf("card %s has no primary action", card.ID)
		}
		insertAfter := card.Operations[primaryIndex].Range.EndLine
		for index := primaryIndex + 1; index < len(card.Operations); index++ {
			if card.Operations[index].Role != "after_action" {
				break
			}
			insertAfter = card.Operations[index].Range.EndLine
		}
		return insertAfter + 1, nil
	case "end", "":
		if len(card.Operations) > 0 {
			return card.Operations[len(card.Operations)-1].Range.EndLine + 1, nil
		}
		if len(card.Annotations) > 0 {
			return card.Annotations[0].Range.StartLine, nil
		}
		return card.Range.EndLine + 1, nil
	default:
		return 0, fmt.Errorf("unsupported operation position %q", position)
	}
}

func renderOperationBlock(id, kind, role string, fields []OperationField) []string {
	lines := []string{
		"  operation " + id + " " + kind + ":",
		"    role: " + formatScalar("role", role),
	}
	for _, field := range fields {
		if field.Name == "" || field.Name == "role" {
			continue
		}
		if field.Multiline {
			lines = append(lines, "    "+field.Name+`: """`)
			for _, contentLine := range strings.Split(strings.ReplaceAll(field.Value, "\r\n", "\n"), "\n") {
				lines = append(lines, "    "+contentLine)
			}
			lines = append(lines, "    "+`"""`)
		} else {
			lines = append(lines, "    "+field.Name+": "+formatScalar(field.Name, field.Value))
		}
	}
	return lines
}

func insertLines(text string, lineNumber int, block []string) string {
	lines := splitLines(text)
	index := lineNumber - 1
	if index < 0 {
		index = 0
	}
	if index > len(lines) {
		index = len(lines)
	}
	before := append([]string{}, lines[:index]...)
	after := append([]string{}, lines[index:]...)
	result := append(before, block...)
	result = append(result, after...)
	return strings.Join(result, "\n")
}

func removeLineRange(text string, startLine, endLine int) string {
	lines := splitLines(text)
	start := startLine - 1
	end := endLine
	if start < 0 {
		start = 0
	}
	if end > len(lines) {
		end = len(lines)
	}
	result := append([]string{}, lines[:start]...)
	result = append(result, lines[end:]...)
	return strings.Join(result, "\n")
}

// OrderedFields converts a map to a stable list for tests or non-UI callers.
func OrderedFields(fields map[string]string) []OperationField {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	sort.Strings(names)
	result := make([]OperationField, 0, len(names))
	for _, name := range names {
		result = append(result, OperationField{Name: name, Value: fields[name]})
	}
	return result
}

// MarshalOperationFields is a small helper used only by diagnostics/tests.
func MarshalOperationFields(fields []OperationField) string {
	encoded, _ := json.Marshal(fields)
	return string(encoded)
}
