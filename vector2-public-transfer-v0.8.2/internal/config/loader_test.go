package config

import (
	"encoding/json"
	"io/fs"
	"testing"

	bundle "vector2/assets"
)

func TestGenericRegistryLoadsAllPackageTypes(t *testing.T) {
	registry, err := Load(bundle.Bundle, "configs")
	if err != nil {
		t.Fatal(err)
	}
	if registry.Platforms["demojet"].ID != "demojet" {
		t.Fatal("DemoJet platform did not load through generic registry")
	}
	if registry.Adapters["mockxml"].ID != "mockxml" {
		t.Fatal("MockXML adapter did not load through generic registry")
	}
	if registry.Cards.FindCard("display_interaction") == nil {
		t.Fatal("card catalog did not load")
	}
	if registry.Operations.FindOperation("display_control") == nil {
		t.Fatal("operation catalog did not load")
	}
}

func TestRegistryResolvesDependenciesAndHashesPackages(t *testing.T) {
	registry, err := Load(bundle.Bundle, "configs")
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []string{"core-operations", "core-cards", "demojet", "mockxml", "mocklegacy", "core-run-profiles"}
	if len(registry.ResolutionOrder) != len(wantOrder) {
		t.Fatalf("unexpected resolution order: %v", registry.ResolutionOrder)
	}
	for i, want := range wantOrder {
		if registry.ResolutionOrder[i] != want {
			t.Fatalf("order %d: want %s got %s", i, want, registry.ResolutionOrder[i])
		}
	}
	for _, record := range registry.PackageRecords {
		if len(record.Hash) != 64 {
			t.Fatalf("package %s does not have SHA-256 identity: %q", record.ID, record.Hash)
		}
		if record.SchemaVersion != "1.0" || record.ResolvedOrder == 0 {
			t.Fatalf("incomplete package record: %+v", record)
		}
	}
	if len(registry.RegistryHash) != 64 {
		t.Fatalf("registry hash missing: %q", registry.RegistryHash)
	}
}

func TestPlatformAndAdapterCanChangeThroughConfigurationOnly(t *testing.T) {
	platformBytes, err := fs.ReadFile(bundle.Bundle, "configs/platforms/demojet.json")
	if err != nil {
		t.Fatal(err)
	}
	var platform map[string]interface{}
	if err := json.Unmarshal(platformBytes, &platform); err != nil {
		t.Fatal(err)
	}
	displays := platform["displays"].([]interface{})
	alpha := displays[0].(map[string]interface{})
	screens := alpha["screens"].([]interface{})
	main := screens[0].(map[string]interface{})
	controls := main["controls"].([]interface{})
	controls[1].(map[string]interface{})["label"] = "SYSTEMS"
	changedPlatform, _ := json.MarshalIndent(platform, "", "  ")
	adapterBytes, err := fs.ReadFile(bundle.Bundle, "configs/adapters/mockxml.json")
	if err != nil {
		t.Fatal(err)
	}
	var adapter map[string]interface{}
	if err := json.Unmarshal(adapterBytes, &adapter); err != nil {
		t.Fatal(err)
	}
	adapter["document"].(map[string]interface{})["root_tag"] = "VECTOR_MOCK_PROCEDURE_V2"
	changedAdapter, _ := json.MarshalIndent(adapter, "", "  ")
	candidate, err := LoadWithOverrides(bundle.Bundle, "configs", map[string][]byte{"configs/platforms/demojet.json": changedPlatform, "configs/adapters/mockxml.json": changedAdapter})
	if err != nil {
		t.Fatal(err)
	}
	control := candidate.Platforms["demojet"].FindDisplay("display.alpha").FindScreen("main").FindControl("R2")
	if control == nil || control.Label != "SYSTEMS" {
		t.Fatalf("platform config change not loaded: %+v", control)
	}
	if candidate.Adapters["mockxml"].Document.RootTag != "VECTOR_MOCK_PROCEDURE_V2" {
		t.Fatal("adapter target syntax change not loaded")
	}
}

func TestInvalidCandidateReportsExactPackageObjectAndField(t *testing.T) {
	content, err := fs.ReadFile(bundle.Bundle, "configs/platforms/demojet.json")
	if err != nil {
		t.Fatal(err)
	}
	var platform map[string]interface{}
	if err := json.Unmarshal(content, &platform); err != nil {
		t.Fatal(err)
	}
	displays := platform["displays"].([]interface{})
	screens := displays[0].(map[string]interface{})["screens"].([]interface{})
	controls := screens[0].(map[string]interface{})["controls"].([]interface{})
	controls[0].(map[string]interface{})["transition"] = "missing-screen"
	changed, _ := json.MarshalIndent(platform, "", "  ")
	_, err = LoadWithOverrides(bundle.Bundle, "configs", map[string][]byte{"configs/platforms/demojet.json": changed})
	if err == nil {
		t.Fatal("invalid transition should be rejected")
	}
	diagnostics := DiagnosticsFromError(err)
	found := false
	for _, d := range diagnostics {
		if d.Code == "UNKNOWN_TRANSITION" && d.PackageID == "demojet" && d.ObjectID == "main" && d.Field == "controls.transition" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected source-linked transition diagnostic: %+v", diagnostics)
	}
}

func TestMissingDependencyAndCycleAreRejected(t *testing.T) {
	content, err := fs.ReadFile(bundle.Bundle, "configs/registry.json")
	if err != nil {
		t.Fatal(err)
	}
	var registry Registry
	if err := json.Unmarshal(content, &registry); err != nil {
		t.Fatal(err)
	}
	registry.Packages[1].Dependencies = []PackageDependency{{ID: "missing", Version: "1.0.0"}}
	changed, _ := json.MarshalIndent(registry, "", "  ")
	_, err = LoadWithOverrides(bundle.Bundle, "configs", map[string][]byte{"configs/registry.json": changed})
	if err == nil {
		t.Fatal("missing dependency should fail")
	}
	found := false
	for _, d := range DiagnosticsFromError(err) {
		if d.Code == "MISSING_DEPENDENCY" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing dependency diagnostic absent: %+v", DiagnosticsFromError(err))
	}

	if err := json.Unmarshal(content, &registry); err != nil {
		t.Fatal(err)
	}
	registry.Packages[0].Dependencies = []PackageDependency{{ID: "core-cards", Version: "1.0.0"}}
	changed, _ = json.MarshalIndent(registry, "", "  ")
	_, err = LoadWithOverrides(bundle.Bundle, "configs", map[string][]byte{"configs/registry.json": changed})
	if err == nil {
		t.Fatal("cycle should fail")
	}
	found = false
	for _, d := range DiagnosticsFromError(err) {
		if d.Code == "DEPENDENCY_CYCLE" {
			found = true
		}
	}
	if !found {
		t.Fatalf("cycle diagnostic absent: %+v", DiagnosticsFromError(err))
	}
}

func TestSlice004AddsScreenTransitionAndCrossDisplayEffectThroughConfigOnly(t *testing.T) {
	content, err := fs.ReadFile(bundle.Bundle, "configs/platforms/demojet.json")
	if err != nil {
		t.Fatal(err)
	}
	var platform map[string]interface{}
	if err := json.Unmarshal(content, &platform); err != nil {
		t.Fatal(err)
	}
	displays := platform["displays"].([]interface{})
	alpha := displays[0].(map[string]interface{})
	screens := alpha["screens"].([]interface{})
	alpha["screens"] = append(screens, map[string]interface{}{"id": "maintenance", "name": "Maintenance", "title": "MAINTENANCE", "maturity": "draft", "controls": []interface{}{}, "elements": []interface{}{map[string]interface{}{"id": "page_title", "name": "Page Title", "kind": "text", "value": "MAINTENANCE", "maturity": "draft"}}})
	main := screens[0].(map[string]interface{})
	main["controls"] = append(main["controls"].([]interface{}), map[string]interface{}{"id": "T1", "label": "MAINT", "semantic_action": "open_maintenance", "transition": "maintenance", "maturity": "draft", "effects": []interface{}{map[string]interface{}{"display": "display.delta", "screen": "standby", "knowledge": "expected"}}})
	changed, _ := json.MarshalIndent(platform, "", "  ")
	candidate, err := LoadWithOverrides(bundle.Bundle, "configs", map[string][]byte{"configs/platforms/demojet.json": changed})
	if err != nil {
		t.Fatal(err)
	}
	binding := candidate.Platforms["demojet"].FindDisplay("display.alpha").FindScreen("main").FindControl("T1")
	if binding == nil || binding.Transition != "maintenance" || len(binding.Effects) != 1 {
		t.Fatalf("configuration-only growth was not loaded: %+v", binding)
	}
	if candidate.Platforms["demojet"].FindDisplay("display.alpha").FindScreen("maintenance") == nil {
		t.Fatal("new configuration-only screen missing")
	}
}

func TestSlice004RejectsInvalidCrossDisplayEffect(t *testing.T) {
	content, err := fs.ReadFile(bundle.Bundle, "configs/platforms/demojet.json")
	if err != nil {
		t.Fatal(err)
	}
	var platform map[string]interface{}
	if err := json.Unmarshal(content, &platform); err != nil {
		t.Fatal(err)
	}
	displays := platform["displays"].([]interface{})
	alpha := displays[0].(map[string]interface{})
	main := alpha["screens"].([]interface{})[0].(map[string]interface{})
	r1 := main["controls"].([]interface{})[0].(map[string]interface{})
	r1["effects"] = []interface{}{map[string]interface{}{"display": "display.missing", "screen": "ghost", "knowledge": "expected"}}
	changed, _ := json.MarshalIndent(platform, "", "  ")
	_, err = LoadWithOverrides(bundle.Bundle, "configs", map[string][]byte{"configs/platforms/demojet.json": changed})
	if err == nil {
		t.Fatal("invalid cross-display effect should be rejected")
	}
	found := false
	for _, diagnostic := range DiagnosticsFromError(err) {
		if diagnostic.Code == "UNKNOWN_EFFECT_DISPLAY" && diagnostic.PackageID == "demojet" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected effect diagnostic: %+v", DiagnosticsFromError(err))
	}
}
