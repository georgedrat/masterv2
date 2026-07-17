package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	bundle "vector2/assets"
)

func TestSlice006RunProfilesProduceImmutableTracedResults(t *testing.T) {
	workspaceDir := t.TempDir()
	workspace, err := NewWorkspace(bundle.Bundle, workspaceDir)
	if err != nil {
		t.Fatal(err)
	}
	initial := workspace.View()
	if len(initial.RunProfiles) != 4 || initial.DefaultRunProfile != "mock-local-failure" {
		t.Fatalf("run profiles not loaded: %+v", initial.RunProfiles)
	}
	view, err := workspace.RunProfile("mock-local-failure")
	if err != nil {
		t.Fatal(err)
	}
	if view.Result == nil || view.Result.OverallStatus != "FAIL" {
		t.Fatalf("failure profile did not fail truthfully: %+v", view.Result)
	}
	if view.Result.Run.SourceType != "vector_run" || view.Result.Run.Profile.ID != "mock-local-failure" {
		t.Fatalf("run record missing profile snapshot: %+v", view.Result.Run)
	}
	if view.Result.RawEvidenceHash == "" || view.Result.Run.ConfigurationHash == "" || len(view.Result.Replay) == 0 {
		t.Fatalf("immutable evidence/replay incomplete: %+v", view.Result)
	}
	runDir := filepath.Dir(view.Result.Run.RawEvidencePath)
	for _, name := range []string{"run-record.json", "compilation.json", "generated-procedure.xml", "raw-result.json", "normalized-result.json"} {
		if _, err := os.Stat(filepath.Join(runDir, name)); err != nil {
			t.Fatalf("missing persisted run artifact %s: %v", name, err)
		}
	}
	data, err := os.ReadFile(filepath.Join(runDir, "run-record.json"))
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]interface{}
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	if record["run_id"] == "" || record["profile"] == nil {
		t.Fatalf("persisted record incomplete: %s", data)
	}

	view, err = workspace.RunProfile("mock-local-pass")
	if err != nil {
		t.Fatal(err)
	}
	if view.Result.OverallStatus != "PASS" {
		t.Fatalf("all-pass profile should pass, got %s", view.Result.OverallStatus)
	}
	for _, card := range view.Result.Cards {
		if card.Status != "PASS" {
			t.Fatalf("all-pass profile produced %s for %s", card.Status, card.CardID)
		}
	}
}

func TestSlice006ScansStandaloneTRFsAsPhysicalOnlyReports(t *testing.T) {
	workspaceDir := t.TempDir()
	workspace, err := NewWorkspace(bundle.Bundle, workspaceDir)
	if err != nil {
		t.Fatal(err)
	}
	view, err := workspace.ScanExternalResults("mock-trf-inbox")
	if err != nil {
		t.Fatal(err)
	}
	if len(view.ExternalReports) != 2 {
		t.Fatalf("expected two seeded TRFs, got %d", len(view.ExternalReports))
	}
	statuses := map[string]bool{}
	for _, report := range view.ExternalReports {
		statuses[report.Status] = true
		if report.SourceType != "external_trf" || report.ReportLevel != "physical_only" || report.SemanticTraceAvailable {
			t.Fatalf("TRF report overstated semantic knowledge: %+v", report)
		}
		if report.Hash == "" || report.RawEvidence == "" || len(report.Physical) != 2 {
			t.Fatalf("TRF report evidence incomplete: %+v", report)
		}
		if !strings.HasSuffix(strings.ToLower(report.Filename), ".trf") {
			t.Fatalf("unexpected artifact %s", report.Filename)
		}
	}
	if !statuses["PASS"] || !statuses["FAIL"] {
		t.Fatalf("expected PASS and FAIL TRF reports: %+v", statuses)
	}
	if _, err := os.Stat(filepath.Join(workspaceDir, "external-reports", "latest-scan.json")); err != nil {
		t.Fatalf("scan index not persisted: %v", err)
	}
}

func TestSlice006RunProfileConfigurationIsPartOfPackageGraph(t *testing.T) {
	workspace, err := NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	view := workspace.View()
	found := false
	for _, pkg := range view.Packages {
		if pkg.ID == "core-run-profiles" {
			found = true
			if pkg.Type != "run_profiles" || pkg.Hash == "" {
				t.Fatalf("run profile package identity incomplete: %+v", pkg)
			}
		}
	}
	if !found {
		t.Fatal("run-profile package missing from resolved registry")
	}
	if len(view.Compilation.Packages) != 6 {
		t.Fatalf("compile snapshot should pin all six packages: %+v", view.Compilation.Packages)
	}
}
