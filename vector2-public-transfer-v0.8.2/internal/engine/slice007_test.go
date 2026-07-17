package engine

import (
	"os"
	"strings"
	"testing"
	bundle "vector2/assets"
)

func TestSlice007ExtractsPinnedProcedureAndCompilesInvocationBoundary(t *testing.T) {
	w, err := NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	view, proc, err := w.ExtractProcedure(ExtractProcedureRequest{CardIDs: []string{"card-open-status", "card-open-details", "card-return-status", "card-return-main"}, ProcedureID: "procedure-status-details-cycle", Name: "Status Details Cycle", Revision: "1.0.0", Mode: "replace_with_call"})
	if err != nil {
		t.Fatal(err)
	}
	if proc.Contract.Requires["display.alpha"].Value != "main" || proc.Contract.Ensures["display.alpha"].Value != "main" {
		t.Fatalf("bad contract: %+v", proc.Contract)
	}
	if len(view.Test.Cards) != 2 || view.Test.Cards[1].Type != "call" {
		t.Fatalf("not replaced: %+v", view.Test.Cards)
	}
	call := view.Test.Cards[1]
	if call.Fields["revision"] != "1.0.0" {
		t.Fatal("pin missing")
	}
	if len(view.Invocations) != 1 || len(view.Invocations[0].CardIDs) != 4 {
		t.Fatalf("invocation missing: %+v", view.Invocations)
	}
	if !strings.Contains(view.Compilation.XML, "<PROCEDURE_CALL") || !strings.Contains(view.Compilation.XML, "<REVISION>1.0.0</REVISION>") {
		t.Fatalf("call target missing:\n%s", view.Compilation.XML)
	}
	if !strings.Contains(view.Compilation.XML, "inv-call-procedure-status-details-cycle::card-open-status") {
		t.Fatalf("effective id missing:\n%s", view.Compilation.XML)
	}
	if _, err := os.Stat(proc.Path); err != nil {
		t.Fatal(err)
	}
	view, newID, err := w.DuplicateCall(call.ID)
	if err != nil {
		t.Fatal(err)
	}
	if newID == call.ID || len(view.Invocations) != 2 {
		t.Fatal("second invocation missing")
	}
	view, err = w.RunProfile("mock-local-pass")
	if err != nil {
		t.Fatal(err)
	}
	if view.Result == nil || view.Result.OverallStatus != "PASS" || len(view.Result.Calls) != 2 {
		t.Fatalf("call results missing: %+v", view.Result)
	}
	if view.Result.Calls[0].InvocationID == view.Result.Calls[1].InvocationID {
		t.Fatal("invocation IDs collided")
	}
}
func TestSlice007RevisionMismatchAndRestartUndo(t *testing.T) {
	dir := t.TempDir()
	w, err := NewWorkspace(bundle.Bundle, dir)
	if err != nil {
		t.Fatal(err)
	}
	view, _, err := w.ExtractProcedure(ExtractProcedureRequest{CardIDs: []string{"card-open-status", "card-open-details", "card-return-status", "card-return-main"}, ProcedureID: "procedure-restart-cycle", Name: "Restart Cycle", Revision: "1.0.0", Mode: "replace_with_call"})
	if err != nil {
		t.Fatal(err)
	}
	call := view.Test.Cards[1]
	view, err = w.PatchField(call.ID, "revision", "2.0.0", false)
	if err != nil {
		t.Fatal(err)
	}
	if view.CanRun {
		t.Fatal("mismatch should block")
	}
	restarted, err := NewWorkspace(bundle.Bundle, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !restarted.View().CanUndoRefactor {
		t.Fatal("undo did not survive restart")
	}
	view, err = restarted.UndoLastRefactor()
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Test.Cards) != 5 || len(view.Procedures) != 0 {
		t.Fatalf("undo failed cards=%d procedures=%d", len(view.Test.Cards), len(view.Procedures))
	}
}
