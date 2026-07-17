package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	bundle "vector2/assets"
)

func TestSlice008ImportsAtomicTimelinePreservesSourceAndRuns(t *testing.T) {
	dir := t.TempDir()
	w, err := NewWorkspace(bundle.Bundle, dir)
	if err != nil {
		t.Fatal(err)
	}
	view, err := w.ImportLegacy(ImportLegacyRequest{AdapterID: "mocklegacy", Filename: "demo-legacy-procedure.xml"})
	if err != nil {
		t.Fatal(err)
	}
	if !view.Migration.Active || view.Migration.Record == nil {
		t.Fatal("migration record missing")
	}
	record := view.Migration.Record
	if record.TotalSteps != 5 || record.MappedSteps != 5 || record.PhysicalFidelityPct != 100 {
		t.Fatalf("bad fidelity: %+v", record)
	}
	if record.CompositeSteps != 1 || len(record.Steps) != 5 {
		t.Fatalf("composite import missing: %+v", record.Steps)
	}
	if len(view.Test.Cards) != 6 {
		t.Fatalf("expected test definition plus five imported cards, got %d", len(view.Test.Cards))
	}
	if view.Test.Cards[1].Type != "imported_atomic" || view.Test.Cards[5].Type != "imported_composite" {
		t.Fatalf("physical granularity lost: %+v", view.Test.Cards)
	}
	if record.UnmappedFieldCount < 3 {
		t.Fatalf("unknown fields were not preserved: %+v", record.Steps)
	}
	if _, err := os.Stat(record.Source.SnapshotPath); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(record.Source.SnapshotPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(source), "LEGACY_RETRY_COUNT") {
		t.Fatal("immutable source snapshot lost unknown field")
	}
	if !strings.Contains(view.Compilation.XML, "<COMMENT_STEP") || !strings.Contains(view.Compilation.XML, "<COMMAND_UNTIL_STEP") {
		t.Fatalf("imported timeline did not compile with legacy adapter:\n%s", view.Compilation.XML)
	}
	view, err = w.RunProfile("mock-legacy-all-pass")
	if err != nil {
		t.Fatal(err)
	}
	if view.Result == nil || view.Result.OverallStatus != "PASS" || len(view.Result.Cards) != 5 {
		t.Fatalf("imported timeline did not run: %+v", view.Result)
	}
	if _, err := os.Stat(filepath.Join(dir, "migrations", "active-migration.json")); err != nil {
		t.Fatal(err)
	}
}

func TestSlice008HumanPromotionPreservesProvenanceAndIsReversible(t *testing.T) {
	dir := t.TempDir()
	w, err := NewWorkspace(bundle.Bundle, dir)
	if err != nil {
		t.Fatal(err)
	}
	view, err := w.ImportLegacy(ImportLegacyRequest{AdapterID: "mocklegacy", Filename: "demo-legacy-procedure.xml"})
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{view.Test.Cards[1].ID, view.Test.Cards[2].ID, view.Test.Cards[3].ID, view.Test.Cards[4].ID}
	view, candidate, err := w.BuildMigrationCandidate(BuildMigrationCandidateRequest{CardIDs: ids, Name: "Open Status Page"})
	if err != nil {
		t.Fatal(err)
	}
	if candidate.Confidence != "human_confirmation_required" || len(candidate.Operations) != 4 {
		t.Fatalf("bad candidate: %+v", candidate)
	}
	if !strings.Contains(candidate.OriginalXML, "COMMENT_STEP") || !strings.Contains(candidate.OriginalXML, "ASSERT_STEP") {
		t.Fatal("candidate lacks original evidence")
	}
	view, err = w.PromoteMigrationCandidate(PromoteMigrationRequest{CandidateID: candidate.ID, Name: candidate.Name, Operations: candidate.Operations})
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Test.Cards) != 3 || view.Test.Cards[1].Type != "display_interaction" || view.Test.Cards[2].Type != "imported_composite" {
		t.Fatalf("promotion did not replace source range: %+v", view.Test.Cards)
	}
	promoted := view.Test.Cards[1]
	if promoted.Fields["migration.status"] != "promoted_semantic" || promoted.Fields["migration.derived_from"] == "" {
		t.Fatalf("promotion provenance missing: %+v", promoted.Fields)
	}
	if len(view.Migration.Comparisons) != 1 || !strings.Contains(view.Migration.Comparisons[0].RegeneratedXML, "NATIVE_INTERACTION") {
		t.Fatalf("comparison missing: %+v", view.Migration.Comparisons)
	}
	for _, op := range promoted.Operations {
		if op.Fields["derived_from"] == "" {
			t.Fatalf("operation provenance missing: %+v", op)
		}
	}
	view, err = w.RunProfile("mock-legacy-all-pass")
	if err != nil {
		t.Fatal(err)
	}
	if view.Result == nil || view.Result.OverallStatus != "PASS" {
		t.Fatalf("promoted mixed-maturity timeline failed: %+v", view.Result)
	}
	if !view.Migration.CanUndoPromotion {
		t.Fatal("promotion should be reversible")
	}
	restarted, err := NewWorkspace(bundle.Bundle, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !restarted.View().Migration.CanUndoPromotion {
		t.Fatal("promotion undo did not survive restart")
	}
	view, err = restarted.UndoMigrationPromotion()
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Test.Cards) != 6 || len(view.Migration.Record.Promotions) != 0 {
		t.Fatalf("undo failed: cards=%d promotions=%d", len(view.Test.Cards), len(view.Migration.Record.Promotions))
	}
}
