package intent

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"vector2/internal/model"
)

// FieldPatch describes one focused edit against a stable semantic entity.
type FieldPatch struct {
	EntityID  string `json:"entity_id"`
	Field     string `json:"field"`
	Value     string `json:"value"`
	Multiline bool   `json:"multiline"`
}

// PatchChange is a human-readable before/after record for one focused field edit.
type PatchChange struct {
	EntityID string `json:"entity_id"`
	Field    string `json:"field"`
	Before   string `json:"before"`
	After    string `json:"after"`
}

// PatchPreview is an atomic, reviewable proposal against one exact source hash.
type PatchPreview struct {
	BaseHash   string        `json:"base_hash"`
	ResultHash string        `json:"result_hash"`
	Changes    []PatchChange `json:"changes"`
	ResultText string        `json:"result_text"`
}

// PreviewFieldPatches applies all requested patches in memory. The caller can
// inspect the change set and later commit it only if BaseHash still matches.
func PreviewFieldPatches(text string, patches []FieldPatch) (PatchPreview, error) {
	if len(patches) == 0 {
		return PatchPreview{}, fmt.Errorf("at least one focused patch is required")
	}
	doc, valid := Parse(text)
	if !valid {
		return PatchPreview{}, fmt.Errorf("raw intent is currently unparseable; repair it before applying visual edits")
	}

	working := text
	changes := make([]PatchChange, 0, len(patches))
	for _, patch := range patches {
		if patch.EntityID == "" || patch.Field == "" {
			return PatchPreview{}, fmt.Errorf("entity_id and field are required for every patch")
		}
		before, found := fieldValue(doc, patch.EntityID, patch.Field)
		if !found {
			return PatchPreview{}, fmt.Errorf("field %s.%s was not found", patch.EntityID, patch.Field)
		}
		next, err := PatchField(working, patch.EntityID, patch.Field, patch.Value, patch.Multiline)
		if err != nil {
			return PatchPreview{}, err
		}
		working = next
		doc, valid = Parse(working)
		if !valid {
			return PatchPreview{}, fmt.Errorf("focused patch produced invalid intent for %s.%s", patch.EntityID, patch.Field)
		}
		if before != patch.Value {
			changes = append(changes, PatchChange{EntityID: patch.EntityID, Field: patch.Field, Before: before, After: patch.Value})
		}
	}

	return PatchPreview{
		BaseHash:   TextHash(text),
		ResultHash: TextHash(working),
		Changes:    changes,
		ResultText: working,
	}, nil
}

// TextHash returns a stable SHA-256 identity for source concurrency checks.
func TextHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func fieldValue(doc *model.TestDocument, entityID, field string) (string, bool) {
	if card := doc.FindCard(entityID); card != nil {
		value, ok := card.Fields[field]
		return value, ok
	}
	if _, op := doc.FindOperation(entityID); op != nil {
		if field == "role" {
			return op.Role, true
		}
		value, ok := op.Fields[field]
		return value, ok
	}
	if _, ann := doc.FindAnnotation(entityID); ann != nil {
		switch field {
		case "scope":
			return ann.Scope, true
		case "target":
			return ann.Target, true
		case "content":
			return ann.Content, true
		}
		value, ok := ann.Fields[field]
		return value, ok
	}
	return "", false
}
