package engine

import (
	"encoding/json"
	"strings"
	"testing"

	"vector2/assets"
)

func TestSlice005StructuredCompilationAndTranslationViews(t *testing.T) {
	workspace, err := NewWorkspace(assets.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	view := workspace.View()
	comp := view.Compilation
	if len(comp.Constructs) != 4 {
		t.Fatalf("expected four card constructs, got %d", len(comp.Constructs))
	}
	cardView, ok := comp.CardViews["card-open-status"]
	if !ok {
		t.Fatal("card-local compilation view missing")
	}
	if strings.Contains(cardView.LocalXML, "VECTOR_MOCK_PROCEDURE") || !strings.Contains(cardView.LocalXML, "INTERACTION_CONTAINER") {
		t.Fatalf("card-local fragment has wrong scope:\n%s", cardView.LocalXML)
	}
	if !strings.Contains(cardView.EffectiveXML, "<TEST_NAME>Display Status Cycle Check</TEST_NAME>") || strings.Contains(cardView.EffectiveXML, "card-open-details") {
		t.Fatalf("effective fragment should include inherited document context and only selected card:\n%s", cardView.EffectiveXML)
	}
	if !strings.Contains(comp.XML, "card-open-details") {
		t.Fatal("complete artifact should contain all cards")
	}

	xml := comp.XML
	repetitions := strings.Index(xml, "<REPETITIONS>1</REPETITIONS>")
	command := strings.Index(xml, `<DISPLAY_COMMAND id="gen-op-open-status-1">`)
	directory := strings.Index(xml, "<FILE_NAME_BASE_DIRECTORY>C:/Vector/Mock</FILE_NAME_BASE_DIRECTORY>")
	if repetitions < 0 || command < 0 || directory < 0 || !(repetitions < command && command < directory) {
		t.Fatalf("named command slot was not rendered between configured fields:\n%s", xml)
	}

	var leafParent, wrapperParent string
	for _, trace := range comp.Trace {
		if trace.GeneratedID == "gen-op-open-status-1" {
			leafParent = trace.ParentGenerated
		}
		if trace.GeneratedID == "gen-op-open-status-wrapper" {
			wrapperParent = trace.ParentGenerated
		}
		if trace.TargetRange.StartLine <= 0 || trace.TargetRange.EndLine < trace.TargetRange.StartLine {
			t.Fatalf("trace target range missing: %+v", trace)
		}
	}
	if leafParent != "gen-op-open-status-wrapper" || wrapperParent != "gen-card-open-status" {
		t.Fatalf("nested trace chain is incomplete: leaf=%s wrapper=%s", leafParent, wrapperParent)
	}

	kinds := map[string]bool{}
	for _, p := range comp.Provenance {
		kinds[p.SourceKind] = true
		if p.TargetRange.StartLine <= 0 {
			t.Fatalf("provenance target range missing: %+v", p)
		}
	}
	for _, expected := range []string{"semantic_field", "platform_binding", "adapter_default", "test", "test_field", "card"} {
		if !kinds[expected] {
			t.Fatalf("expected provenance source kind %s, got %+v", expected, kinds)
		}
	}
}

func TestSlice005NamedSlotOrderChangesThroughAdapterConfigurationOnly(t *testing.T) {
	assetsRoot := copyEmbeddedAssets(t)
	workspace, err := NewWorkspaceFromDirectory(assetsRoot, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, err := workspace.PackageSource("mockxml")
	if err != nil {
		t.Fatal(err)
	}
	var adapter map[string]interface{}
	if err := json.Unmarshal([]byte(source.Text), &adapter); err != nil {
		t.Fatal(err)
	}
	constructs := adapter["constructs"].(map[string]interface{})
	envelope := constructs["command_envelope"].(map[string]interface{})
	envelope["content_order"] = []interface{}{"field:REPETITIONS", "field:FILE_NAME_BASE_DIRECTORY", "slot:command"}
	changed, _ := json.MarshalIndent(adapter, "", "  ")
	view, result, err := workspace.ApplyPackage("mockxml", source.Hash, string(changed)+"\n")
	if err != nil {
		t.Fatal(err)
	}
	if !result.Valid {
		t.Fatalf("valid named-slot configuration rejected: %+v", result.Diagnostics)
	}
	xml := view.Compilation.XML
	directory := strings.Index(xml, "<FILE_NAME_BASE_DIRECTORY>C:/Vector/Mock</FILE_NAME_BASE_DIRECTORY>")
	command := strings.Index(xml, `<DISPLAY_COMMAND id="gen-op-open-status-1">`)
	if directory < 0 || command < 0 || directory > command {
		t.Fatalf("configuration-only content-order change was not reflected:\n%s", xml)
	}
}

func TestSlice005RejectsUnknownNamedSlotAndKeepsActiveCompiler(t *testing.T) {
	assetsRoot := copyEmbeddedAssets(t)
	workspace, err := NewWorkspaceFromDirectory(assetsRoot, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, err := workspace.PackageSource("mockxml")
	if err != nil {
		t.Fatal(err)
	}
	var adapter map[string]interface{}
	if err := json.Unmarshal([]byte(source.Text), &adapter); err != nil {
		t.Fatal(err)
	}
	mappings := adapter["operation_mappings"].([]interface{})
	for _, raw := range mappings {
		mapping := raw.(map[string]interface{})
		if mapping["operation_kind"] == "display_control" {
			mapping["child_slot"] = "missing-slot"
		}
	}
	changed, _ := json.MarshalIndent(adapter, "", "  ")
	view, result, err := workspace.ApplyPackage("mockxml", source.Hash, string(changed)+"\n")
	if err != nil {
		t.Fatal(err)
	}
	if result.Valid {
		t.Fatal("unknown child slot should be rejected")
	}
	if !strings.Contains(view.Compilation.XML, `<DISPLAY_COMMAND id="gen-op-open-status-1">`) {
		t.Fatal("last active compiler was not preserved")
	}
	found := false
	for _, d := range result.Diagnostics {
		if d.Code == "UNKNOWN_CHILD_SLOT" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing UNKNOWN_CHILD_SLOT diagnostic: %+v", result.Diagnostics)
	}
}
