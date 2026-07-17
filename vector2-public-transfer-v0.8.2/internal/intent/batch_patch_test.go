package intent

import (
	"strings"
	"testing"
)

func TestPreviewFieldPatchesIsAtomicAndReviewable(t *testing.T) {
	source := `vector_intent_version: 0

card card-a display_interaction:
  name: "Original"
  operation op-a fixed_wait:
    role: "after_action"
    duration_ms: 1000
    reason: "Original reason"
`
	patches := []FieldPatch{
		{EntityID: "card-a", Field: "name", Value: "Updated", Multiline: false},
		{EntityID: "op-a", Field: "duration_ms", Value: "2500", Multiline: false},
		{EntityID: "op-a", Field: "reason", Value: "Updated reason", Multiline: false},
	}
	preview, err := PreviewFieldPatches(source, patches)
	if err != nil {
		t.Fatalf("preview patches: %v", err)
	}
	if preview.BaseHash != TextHash(source) {
		t.Fatalf("base hash does not identify original source")
	}
	if preview.ResultHash == preview.BaseHash {
		t.Fatalf("result hash should change")
	}
	if len(preview.Changes) != 3 {
		t.Fatalf("expected 3 reviewable changes, got %d", len(preview.Changes))
	}
	if !strings.Contains(preview.ResultText, `name: "Updated"`) || !strings.Contains(preview.ResultText, `duration_ms: 2500`) {
		t.Fatalf("result text did not contain focused changes:\n%s", preview.ResultText)
	}
	if !strings.Contains(preview.ResultText, `reason: "Updated reason"`) {
		t.Fatalf("reason patch missing")
	}
	if _, valid := Parse(preview.ResultText); !valid {
		t.Fatalf("atomic preview must remain parseable")
	}
}

func TestPreviewFieldPatchesRejectsInvalidCanonicalSource(t *testing.T) {
	source := `vector_intent_version: 0
card card-a display_interaction:
  name:
`
	_, err := PreviewFieldPatches(source, []FieldPatch{{EntityID: "card-a", Field: "name", Value: "Updated"}})
	if err == nil {
		t.Fatalf("expected invalid source to block structured patch preview")
	}
}
