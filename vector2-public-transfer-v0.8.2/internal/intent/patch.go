package intent

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// PatchField performs a focused source patch against an existing semantic field.
func PatchField(text, entityID, field, value string, multiline bool) (string, error) {
	doc, valid := Parse(text)
	if !valid {
		return text, fmt.Errorf("raw intent is currently unparseable; repair it before applying visual edits")
	}
	var start, end int
	for _, source := range doc.FieldSources {
		if source.EntityID == entityID && source.Field == field {
			start = source.Range.StartLine
			end = source.Range.EndLine
			break
		}
	}
	if start == 0 {
		return text, fmt.Errorf("field %s.%s was not found", entityID, field)
	}
	lines := splitLines(text)
	indent := leadingSpaces(lines[start-1])
	var replacement []string
	if multiline {
		replacement = append(replacement, strings.Repeat(" ", indent)+field+`: """`)
		contentLines := strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n")
		for _, contentLine := range contentLines {
			replacement = append(replacement, strings.Repeat(" ", indent)+contentLine)
		}
		replacement = append(replacement, strings.Repeat(" ", indent)+`"""`)
	} else {
		replacement = []string{strings.Repeat(" ", indent) + field + ": " + formatScalar(field, value)}
	}

	before := append([]string{}, lines[:start-1]...)
	after := append([]string{}, lines[end:]...)
	result := append(before, replacement...)
	result = append(result, after...)
	return strings.Join(result, "\n"), nil
}

func leadingSpaces(line string) int {
	count := 0
	for _, r := range line {
		if r != ' ' {
			break
		}
		count++
	}
	return count
}

func formatScalar(field, value string) string {
	if strings.HasSuffix(field, "_ms") {
		if _, err := strconv.Atoi(value); err == nil {
			return value
		}
	}
	encoded, _ := json.Marshal(value)
	return string(encoded)
}
