package engine

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vector2/internal/intent"
	"vector2/internal/model"

	bundle "vector2/assets"
)

func TestSlice004RetainsFullLifecycleAcrossMultipleCards(t *testing.T) {
	workspace, err := NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	initial := workspace.View()
	if !initial.CanRun {
		t.Fatalf("configured default timeline should be runnable: %+v %+v", initial.CardStates, initial.Compilation.Diagnostics)
	}
	if initial.Document.ParseStatus != "valid" {
		t.Fatalf("default intent should be parseable: %+v", initial.Document.Diagnostics)
	}
	if !strings.Contains(initial.Compilation.XML, "<CONTROL>R1</CONTROL>") || !strings.Contains(initial.Compilation.XML, "<EXPECTED_SCREEN>status</EXPECTED_SCREEN>") {
		t.Fatalf("MockXML did not contain configured platform binding:\n%s", initial.Compilation.XML)
	}
	view, err := workspace.PatchField("op-wait-status", "duration_ms", "3000", false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(view.Compilation.XML, "<DURATION_MS>3000</DURATION_MS>") {
		t.Fatalf("raw intent patch did not flow through compilation:\n%s", view.Compilation.XML)
	}
	if len(view.Compilation.Trace) < 9 || len(view.Compilation.Provenance) == 0 {
		t.Fatal("expected complete trace and field provenance across both cards")
	}
	view, err = workspace.RunFake()
	if err != nil {
		t.Fatal(err)
	}
	if view.Result == nil || len(view.Result.Cards) != 4 {
		t.Fatalf("expected four executable card results: %+v", view.Result)
	}
	first := view.Result.Cards[0]
	if first.Status != "FAIL" {
		t.Fatalf("expected first card FAIL, got %s", first.Status)
	}
	want := []string{"PASS", "PASS", "PASS", "FAIL", "NOT_RUN", "NOT_RUN"}
	if len(first.Operations) != len(want) {
		t.Fatalf("expected %d first-card operation results, got %d", len(want), len(first.Operations))
	}
	for index, status := range want {
		if first.Operations[index].Status != status {
			t.Fatalf("operation %d: expected %s, got %s", index, status, first.Operations[index].Status)
		}
	}
	if first.Operations[3].Actual != "unknown" {
		t.Fatalf("failed destination assertion must not invent actual state: %+v", first.Operations[3])
	}
}

func TestInvalidRawPreservesLastValidModel(t *testing.T) {
	workspace, err := NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	validView, err := workspace.PatchField("op-open-status", "control", "R1", false)
	if err != nil {
		t.Fatal(err)
	}
	invalidText := strings.TrimSuffix(validView.Document.Text, "\n") + "\n  broken syntax"
	invalidView, err := workspace.UpdateRaw(invalidText)
	if err != nil {
		t.Fatal(err)
	}
	if invalidView.Document.ParseStatus != "invalid" || !invalidView.Document.VisualStale {
		t.Fatalf("expected invalid raw state with stale visual model: %+v", invalidView.Document)
	}
	if invalidView.Test == nil || invalidView.Test.FindCard("card-open-status") == nil {
		t.Fatal("last valid semantic model should remain available")
	}
	if !strings.Contains(invalidView.Compilation.XML, "<CONTROL>R1</CONTROL>") {
		t.Fatal("last valid compilation should remain visible while raw text is invalid")
	}
}

func TestInvalidCanonicalSourceSurvivesRestartWithLastValidVisualSnapshot(t *testing.T) {
	workspaceDir := t.TempDir()
	workspace, err := NewWorkspace(bundle.Bundle, workspaceDir)
	if err != nil {
		t.Fatal(err)
	}
	validView, err := workspace.PatchField("op-open-status", "control", "R1", false)
	if err != nil {
		t.Fatal(err)
	}
	invalidText := strings.TrimSuffix(validView.Document.Text, "\n") + "\n  broken syntax"
	invalidView, err := workspace.UpdateRaw(invalidText)
	if err != nil {
		t.Fatal(err)
	}
	if !invalidView.Document.VisualStale {
		t.Fatal("expected visual model to be stale before restart")
	}

	restarted, err := NewWorkspace(bundle.Bundle, workspaceDir)
	if err != nil {
		t.Fatalf("restart should recover last-valid snapshot without overwriting invalid canonical text: %v", err)
	}
	restartedView := restarted.View()
	if restartedView.Document.ParseStatus != "invalid" || !restartedView.Document.VisualStale {
		t.Fatalf("restart should retain invalid canonical state: %+v", restartedView.Document)
	}
	if restartedView.Document.Text != invalidText {
		t.Fatal("restart overwrote the invalid canonical source")
	}
	if !strings.Contains(restartedView.Compilation.XML, "<CONTROL>R1</CONTROL>") {
		t.Fatal("restart did not restore the last-valid compiled visual snapshot")
	}
	if restartedView.Document.LastValidHash == "" || restartedView.Document.LastValidText == "" {
		t.Fatal("last-valid snapshot metadata should be available")
	}
}

func TestParseableSemanticFindingUsesCurrentModelNotStaleSnapshot(t *testing.T) {
	workspace, err := NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	view, err := workspace.PatchField("op-open-status", "control", "R9", false)
	if err != nil {
		t.Fatal(err)
	}
	if view.Document.ParseStatus != "valid" || view.Document.VisualStale {
		t.Fatalf("parseable semantic finding must remain current, not stale: %+v", view.Document)
	}
	if view.ModelStatus != "invalid" || view.CanRun {
		t.Fatalf("unsupported control should produce a current invalid model: status=%s canRun=%v", view.ModelStatus, view.CanRun)
	}
	card := view.Test.FindCard("card-open-status")
	if card == nil {
		t.Fatal("current semantic card missing")
	}
	_, operation := view.Test.FindOperation("op-open-status")
	if operation == nil || operation.Fields["control"] != "R9" {
		t.Fatalf("current visual model should reflect parseable raw edit: %+v", operation)
	}
}

func TestFocusedPatchPreviewAndApplyAreAtomic(t *testing.T) {
	workspace, err := NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	patches := []intent.FieldPatch{
		{EntityID: "card-open-status", Field: "name", Value: "Open Status Safely"},
		{EntityID: "op-wait-status", Field: "duration_ms", Value: "3500"},
		{EntityID: "op-wait-status", Field: "reason", Value: "Wait for stable evidence."},
	}
	preview, beforeView, err := workspace.PreviewPatches(patches)
	if err != nil {
		t.Fatal(err)
	}
	if beforeView.Test.FindCard("card-open-status").Name != "Open Status Page" {
		t.Fatal("preview must not mutate the workspace")
	}
	if len(preview.Changes) != 3 {
		t.Fatalf("expected 3 reviewable changes, got %d", len(preview.Changes))
	}
	afterView, err := workspace.ApplyPatches(preview.BaseHash, patches)
	if err != nil {
		t.Fatal(err)
	}
	if afterView.Test.FindCard("card-open-status").Name != "Open Status Safely" {
		t.Fatal("atomic patch did not update card name")
	}
	if !strings.Contains(afterView.Compilation.XML, "<DURATION_MS>3500</DURATION_MS>") {
		t.Fatal("atomic patch did not flow through target compilation")
	}
	if _, err := workspace.ApplyPatches(preview.BaseHash, patches); err == nil {
		t.Fatal("stale preview hash should be rejected after source changes")
	}
}

func TestRepairingInvalidRawResynchronizesAllViews(t *testing.T) {
	workspace, err := NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	valid, err := workspace.PatchField("op-open-status", "control", "R1", false)
	if err != nil {
		t.Fatal(err)
	}
	invalidText := strings.Replace(valid.Document.Text, `  name: "Open Status Page"`, "  name:", 1)
	invalid, err := workspace.UpdateRaw(invalidText)
	if err != nil {
		t.Fatal(err)
	}
	if !invalid.Document.VisualStale || invalid.Document.StructuredEdits {
		t.Fatal("invalid source should produce stale read-only visual views")
	}
	repairedText := strings.Replace(invalid.Document.Text, "  name:\n", `  name: "Open Status Page Repaired"`+"\n", 1)
	repaired, err := workspace.UpdateRaw(repairedText)
	if err != nil {
		t.Fatal(err)
	}
	if repaired.Document.ParseStatus != "valid" || repaired.Document.VisualStale || !repaired.Document.StructuredEdits {
		t.Fatalf("repaired source did not resynchronize: %+v", repaired.Document)
	}
	if repaired.Test.FindCard("card-open-status").Name != "Open Status Page Repaired" {
		t.Fatal("current visual card did not update from repaired raw source")
	}
	if !strings.Contains(repaired.Compilation.XML, "<CONTROL>R1</CONTROL>") {
		t.Fatal("target compilation did not resynchronize from repaired raw source")
	}
}

func TestSlice003AppliesValidatedPackageWithoutRecompilingEngine(t *testing.T) {
	assetsRoot := copyEmbeddedAssets(t)
	workspace, err := NewWorkspaceFromDirectory(assetsRoot, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, err := workspace.PackageSource("demojet")
	if err != nil {
		t.Fatal(err)
	}
	var platform map[string]interface{}
	if err := json.Unmarshal([]byte(source.Text), &platform); err != nil {
		t.Fatal(err)
	}
	displays := platform["displays"].([]interface{})
	screens := displays[0].(map[string]interface{})["screens"].([]interface{})
	controls := screens[0].(map[string]interface{})["controls"].([]interface{})
	controls[1].(map[string]interface{})["label"] = "SYSTEMS"
	changedBytes, _ := json.MarshalIndent(platform, "", "  ")
	changed := string(changedBytes) + "\n"
	preview, err := workspace.PreviewPackage("demojet", changed)
	if err != nil {
		t.Fatal(err)
	}
	if !preview.Valid {
		t.Fatalf("valid package rejected: %+v", preview.Diagnostics)
	}
	view, applied, err := workspace.ApplyPackage("demojet", source.Hash, changed)
	if err != nil {
		t.Fatal(err)
	}
	if !applied.Valid {
		t.Fatal("package was not activated")
	}
	binding := view.Platform.FindDisplay("display.alpha").FindScreen("main").FindControl("R2")
	if binding == nil || binding.Label != "SYSTEMS" {
		t.Fatalf("active platform did not update: %+v", binding)
	}
	if view.Configuration.Status != "active" || view.Configuration.RegistryHash == "" {
		t.Fatalf("configuration view incomplete: %+v", view.Configuration)
	}
	if len(view.Compilation.Packages) != 6 || view.Compilation.RegistryHash == "" {
		t.Fatalf("compile record did not pin packages: %+v", view.Compilation.Packages)
	}
	if view.Configuration.Packages[2].Hash == source.Hash {
		t.Fatal("package identity hash did not change")
	}
}

func TestSlice003RejectsInvalidCandidateAndKeepsLastActiveRegistry(t *testing.T) {
	assetsRoot := copyEmbeddedAssets(t)
	workspace, err := NewWorkspaceFromDirectory(assetsRoot, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source, err := workspace.PackageSource("demojet")
	if err != nil {
		t.Fatal(err)
	}
	var platform map[string]interface{}
	if err := json.Unmarshal([]byte(source.Text), &platform); err != nil {
		t.Fatal(err)
	}
	displays := platform["displays"].([]interface{})
	screens := displays[0].(map[string]interface{})["screens"].([]interface{})
	controls := screens[0].(map[string]interface{})["controls"].([]interface{})
	controls[0].(map[string]interface{})["transition"] = "missing-screen"
	changedBytes, _ := json.MarshalIndent(platform, "", "  ")
	view, change, err := workspace.ApplyPackage("demojet", source.Hash, string(changedBytes))
	if err != nil {
		t.Fatal(err)
	}
	if change.Valid {
		t.Fatal("invalid package should not activate")
	}
	if view.Configuration.Status != "candidate_rejected" || len(view.Configuration.Diagnostics) == 0 {
		t.Fatalf("rejection not visible: %+v", view.Configuration)
	}
	active, err := workspace.PackageSource("demojet")
	if err != nil {
		t.Fatal(err)
	}
	if active.Hash != source.Hash {
		t.Fatal("invalid candidate replaced active package")
	}
	binding := view.Platform.FindDisplay("display.alpha").FindScreen("main").FindControl("R1")
	if binding == nil || binding.Transition != "status" {
		t.Fatalf("last active registry was not retained: %+v", binding)
	}
}

func TestSlice003AdapterPackageChangesTargetAndResetRestoresBaseline(t *testing.T) {
	assetsRoot := copyEmbeddedAssets(t)
	workspace, err := NewWorkspaceFromDirectory(assetsRoot, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = workspace.PatchField("op-open-status", "control", "R1", false); err != nil {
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
	adapter["document"].(map[string]interface{})["root_tag"] = "VECTOR_MOCK_PROCEDURE_V2"
	changedBytes, _ := json.MarshalIndent(adapter, "", "  ")
	view, change, err := workspace.ApplyPackage("mockxml", source.Hash, string(changedBytes))
	if err != nil {
		t.Fatal(err)
	}
	if !change.Valid {
		t.Fatalf("adapter rejected: %+v", change.Diagnostics)
	}
	if !strings.Contains(view.Compilation.XML, "<VECTOR_MOCK_PROCEDURE_V2>") {
		t.Fatalf("target did not update from adapter package:\n%s", view.Compilation.XML)
	}
	view, err = workspace.ResetConfiguration()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(view.Compilation.XML, "VECTOR_MOCK_PROCEDURE_V2") {
		t.Fatal("baseline reset did not restore adapter")
	}
	if !strings.Contains(view.Compilation.XML, "<VECTOR_MOCK_PROCEDURE>") {
		t.Fatal("baseline root tag absent after reset")
	}
}

func copyEmbeddedAssets(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	err := fs.WalkDir(bundle.Bundle, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		target := filepath.Join(root, filepath.FromSlash(path))
		if entry.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		content, err := fs.ReadFile(bundle.Bundle, path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, content, 0644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestSlice004PropagatesMultiDisplayKnowledgeAndCrossEffects(t *testing.T) {
	workspace, err := NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	view := workspace.View()
	if len(view.CardStates) != 5 {
		t.Fatalf("expected test definition plus four interaction states, got %d", len(view.CardStates))
	}
	initial := view.CardStates[0].After.Displays
	assertState(t, initial, "display.alpha", "main", "assumed")
	assertState(t, initial, "display.beta", "overview", "verified")
	assertState(t, initial, "display.gamma", "normal", "known")
	assertState(t, initial, "display.delta", "unknown", "unknown")
	afterStatus := view.CardStates[1].After.Displays
	assertState(t, afterStatus, "display.alpha", "status", "expected")
	assertState(t, afterStatus, "display.beta", "mode", "expected")
	assertState(t, afterStatus, "display.gamma", "alert", "expected")
	assertState(t, afterStatus, "display.delta", "unknown", "unknown")
	afterDetails := view.CardStates[2].After.Displays
	assertState(t, afterDetails, "display.alpha", "details", "expected")
	assertState(t, afterDetails, "display.beta", "mode", "expected")
	assertState(t, afterDetails, "display.gamma", "alert", "expected")
}

func TestSlice004EarlierTransitionImmediatelyInvalidatesDownstreamCard(t *testing.T) {
	workspace, err := NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	view, err := workspace.PatchField("op-open-status", "control", "R2", false)
	if err != nil {
		t.Fatal(err)
	}
	if view.ModelStatus != "invalid" || view.CanRun {
		t.Fatalf("downstream mismatch should block execution: status=%s canRun=%v", view.ModelStatus, view.CanRun)
	}
	found := false
	for _, diagnostic := range view.CardStates[2].Diagnostics {
		if diagnostic.EntityID == "op-open-details" && strings.Contains(diagnostic.Message, "expects status") && strings.Contains(diagnostic.Message, "configuration") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected source-linked downstream state mismatch: %+v", view.CardStates[2].Diagnostics)
	}
	state := view.CardStates[1].After.Displays
	assertState(t, state, "display.alpha", "configuration", "expected")
	assertState(t, state, "display.beta", "overview", "verified")
	assertState(t, state, "display.gamma", "normal", "known")
}

func TestSlice004PartialScreenAndUnknownTransitionRemainExplicit(t *testing.T) {
	workspace, err := NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	view, err := workspace.PatchField("op-open-details", "control", "R3", false)
	if err != nil {
		t.Fatal(err)
	}
	state := view.CardStates[2].After.Displays["display.alpha"]
	if state.Value != "diagnostics" || state.Knowledge != "expected" {
		t.Fatalf("partial modeled screen should remain usable and labeled: %+v", state)
	}
	screen := view.Platform.FindDisplay("display.alpha").FindScreen("diagnostics")
	if screen == nil || screen.Maturity != "partial" {
		t.Fatalf("partial screen metadata missing: %+v", screen)
	}
	view, err = workspace.PatchField("op-open-details", "screen", "diagnostics", false)
	if err != nil {
		t.Fatal(err)
	}
	view, err = workspace.PatchField("op-open-details", "control", "T2", false)
	if err != nil {
		t.Fatal(err)
	}
	if view.CardStates[2].After.Displays["display.alpha"].Value != "unknown" {
		t.Fatalf("unresolved partial transition must produce unknown state: %+v", view.CardStates[2].After.Displays["display.alpha"])
	}
	foundWarning := false
	for _, diagnostic := range view.CardStates[2].Diagnostics {
		if diagnostic.Severity == "warning" && strings.Contains(diagnostic.Message, "unresolved transition") {
			foundWarning = true
		}
	}
	if !foundWarning {
		t.Fatalf("expected unresolved partial-transition warning: %+v", view.CardStates[2].Diagnostics)
	}
}

func assertState(t *testing.T, states map[string]model.StateValue, display, value, knowledge string) {
	t.Helper()
	actual := states[display]
	if actual.Value != value || actual.Knowledge != knowledge {
		t.Fatalf("%s: expected %s/%s, got %+v", display, value, knowledge, actual)
	}
}
