package intent

import (
	"strings"
	"testing"
)

const operationEditFixture = `vector_intent_version: 0

card card-test test_definition:
  name: "Test"
  platform: "demojet@1.0.0"

card card-interaction display_interaction:
  name: "Interaction"
  operation op-action display_control:
    role: "primary_action"
    display: "display.alpha"
    screen: "main"
    control: "R1"
  operation op-assert display_assertion:
    role: "expected_transition"
    display: "display.alpha"
    element: "page_title"
    operator: "equals"
    expected: "STATUS"
`

func TestAddWaitBeforeAndAfterPrimary(t *testing.T) {
	text, beforeID, err := AddOperation(operationEditFixture, "card-interaction", "fixed_wait", "before_action", "before_primary", []OperationField{{Name: "duration_ms", Value: "500"}, {Name: "reason", Value: "Prepare"}})
	if err != nil {
		t.Fatal(err)
	}
	text, afterID, err := AddOperation(text, "card-interaction", "fixed_wait", "after_action", "after_primary", []OperationField{{Name: "duration_ms", Value: "1000"}, {Name: "reason", Value: "Stabilize"}})
	if err != nil {
		t.Fatal(err)
	}
	doc, valid := Parse(text)
	if !valid {
		t.Fatalf("edited document is invalid: %#v\n%s", doc.Diagnostics, text)
	}
	card := doc.FindCard("card-interaction")
	if card == nil || len(card.Operations) != 4 {
		t.Fatalf("expected four operations: %#v", card)
	}
	if card.Operations[0].ID != beforeID || card.Operations[1].ID != "op-action" || card.Operations[2].ID != afterID || card.Operations[3].ID != "op-assert" {
		t.Fatalf("unexpected operation order: %#v", card.Operations)
	}
}

func TestDeleteAndRelocateOperation(t *testing.T) {
	text, waitID, err := AddOperation(operationEditFixture, "card-interaction", "fixed_wait", "after_action", "after_primary", []OperationField{{Name: "duration_ms", Value: "1000"}, {Name: "reason", Value: "Stabilize"}})
	if err != nil {
		t.Fatal(err)
	}
	text, err = RelocateOperation(text, waitID, "before_action", "before_primary")
	if err != nil {
		t.Fatal(err)
	}
	doc, valid := Parse(text)
	if !valid {
		t.Fatalf("relocated document is invalid: %#v\n%s", doc.Diagnostics, text)
	}
	card := doc.FindCard("card-interaction")
	if card.Operations[0].ID != waitID || card.Operations[0].Role != "before_action" {
		t.Fatalf("wait was not moved before action: %#v", card.Operations)
	}
	text, err = DeleteOperation(text, waitID)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(text, waitID) {
		t.Fatalf("operation still exists after delete:\n%s", text)
	}
	if _, valid := Parse(text); !valid {
		t.Fatalf("document invalid after delete:\n%s", text)
	}
}
