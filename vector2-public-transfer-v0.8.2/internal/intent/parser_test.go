package intent

import (
	"io/fs"
	"strings"
	"testing"

	bundle "vector2/assets"
)

func TestParseAndFocusedPatch(t *testing.T) {
	content, err := fs.ReadFile(bundle.Bundle, "defaults/display-status-check.v2i")
	if err != nil {
		t.Fatal(err)
	}
	doc, valid := Parse(string(content))
	if !valid {
		t.Fatalf("default intent should parse: %+v", doc.Diagnostics)
	}
	if len(doc.Cards) != 5 {
		t.Fatalf("expected 5 cards, got %d", len(doc.Cards))
	}
	patched, err := PatchField(string(content), "op-open-status", "control", "R1", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(patched, `control: "R1"`) {
		t.Fatalf("focused patch did not update control:\n%s", patched)
	}
	if !strings.Contains(patched, "R1 changes Display Alpha") {
		t.Fatal("focused patch damaged unrelated multiline content")
	}
	patchedDoc, patchedValid := Parse(patched)
	if !patchedValid {
		t.Fatalf("patched intent should parse: %+v", patchedDoc.Diagnostics)
	}
	_, operation := patchedDoc.FindOperation("op-open-status")
	if operation == nil || operation.Fields["control"] != "R1" {
		t.Fatalf("patched semantic model did not preserve the new control: %+v", operation)
	}
}

func TestInvalidTextIsDiagnosed(t *testing.T) {
	text := "vector_intent_version: 0\n\ncard card-one test_definition:\n  purpose: \"\"\"\nunclosed"
	doc, valid := Parse(text)
	if valid {
		t.Fatal("expected unclosed multiline content to be invalid")
	}
	if len(doc.Diagnostics) == 0 {
		t.Fatal("expected syntax diagnostics")
	}
}
