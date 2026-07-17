package server

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	bundle "vector2/assets"
	"vector2/internal/engine"
	"vector2/internal/model"
)

func TestConfigurationPackageAPIValidatesAndActivates(t *testing.T) {
	assetsRoot := copyAssets(t)
	workspace, err := engine.NewWorkspaceFromDirectory(assetsRoot, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	webFS, err := fs.Sub(os.DirFS(assetsRoot), "web")
	if err != nil {
		t.Fatal(err)
	}
	handler := New(workspace, webFS).Handler()

	get := httptest.NewRequest(http.MethodGet, "/api/configuration/package?id=mockxml", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, get)
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET package: %d %s", recorder.Code, recorder.Body.String())
	}
	var source struct{ Text, Hash string }
	if err := json.Unmarshal(recorder.Body.Bytes(), &source); err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(source.Text, `"root_tag": "VECTOR_MOCK_PROCEDURE"`, `"root_tag": "VECTOR_MOCK_PROCEDURE_V2"`, 1)
	body, _ := json.Marshal(map[string]string{"package_id": "mockxml", "base_hash": source.Hash, "text": changed})
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/configuration/package/apply", bytes.NewReader(body)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("apply package: %d %s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Workspace engine.WorkspaceView       `json:"workspace"`
		Change    engine.ConfigurationChange `json:"change"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if !response.Change.Valid || response.Workspace.Configuration.Status != "active" {
		t.Fatalf("package not activated: %+v", response.Change)
	}
	if !strings.Contains(response.Workspace.Compilation.XML, "VECTOR_MOCK_PROCEDURE_V2") {
		t.Fatal("active adapter did not change target artifact")
	}
}

func TestStaticUIContainsSlice007RunTranslationAndPlatformSurfaces(t *testing.T) {
	content, err := fs.ReadFile(bundle.Bundle, "web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	if !strings.Contains(text, "Configuration Registry") || !strings.Contains(text, "configurationPackages") || !strings.Contains(text, "displayTabs") || !strings.Contains(text, "platformStateGrid") {
		t.Fatal("Slice 007 platform/configuration surfaces missing")
	}
	for _, required := range []string{"Run Selected Profile", "Scan TRFs", "runProfileSelect", "discoveryProfileSelect", "runCenter"} {
		if !strings.Contains(text, required) {
			t.Fatalf("Slice 007 Run Center surface missing %q", required)
		}
	}
	js, err := fs.ReadFile(bundle.Bundle, "web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	jsText := string(js)
	if !strings.Contains(jsText, "/api/configuration/package/preview") || !strings.Contains(jsText, "Activate Package") || !strings.Contains(jsText, "displayPhase") || !strings.Contains(jsText, "cross-effect-note") {
		t.Fatal("Slice 007 browser workflow missing")
	}
	for _, required := range []string{"/api/results/scan", "Physical-only report", "trace <b>unavailable", "TRUTHFUL SEMANTIC REPLAY", "renderRunCenter"} {
		if !strings.Contains(jsText, required) {
			t.Fatalf("Slice 007 run/result browser workflow missing %q", required)
		}
	}
	if !strings.Contains(jsText, "After state is read-only.") || !strings.Contains(jsText, `action && action.fields.control === layoutControl.id ? " selected" : ""`) {
		t.Fatal("Slice 007 repairability cues are missing")
	}
	if strings.Contains(jsText, `selectedDisplayId = selectedAction.fields.display;
        displayPhase = "after";`) {
		t.Fatal("timeline card selection must preserve the user's Before/After phase")
	}
	for _, required := range []string{"Card-local", "Effective", "Complete artifact", "STRUCTURED TARGET & NAMED SLOTS", "renderCodeLines", "findFieldRange"} {
		if !strings.Contains(jsText, required) {
			t.Fatalf("Slice 007 translation inspector surface missing %q", required)
		}
	}
	for _, required := range []string{"Extract Selected", "REUSABLE PROCEDURES", "Extract Reusable Procedure", "procedureMode"} {
		if !strings.Contains(text, required) {
			t.Fatalf("Slice 007 reusable surface missing %q", required)
		}
	}
	for _, required := range []string{"/api/procedures/extract", "/api/procedures/duplicate-call", "/api/procedures/undo", "Add Another Invocation", "renderProcedureLibrary"} {
		if !strings.Contains(jsText, required) {
			t.Fatalf("Slice 007 reusable workflow missing %q", required)
		}
	}
}

func copyAssets(t *testing.T) string {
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

func TestSlice007RunAndTRFScanAPIs(t *testing.T) {
	workspace, err := engine.NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	webFS, err := fs.Sub(bundle.Bundle, "web")
	if err != nil {
		t.Fatal(err)
	}
	handler := New(workspace, webFS).Handler()
	runBody, _ := json.Marshal(map[string]string{"profile_id": "mock-local-pass"})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(runBody)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("run API: %d %s", recorder.Code, recorder.Body.String())
	}
	var runView engine.WorkspaceView
	if err := json.Unmarshal(recorder.Body.Bytes(), &runView); err != nil {
		t.Fatal(err)
	}
	if runView.Result == nil || runView.Result.OverallStatus != "PASS" {
		t.Fatalf("run API did not return full result: %+v", runView.Result)
	}
	scanBody, _ := json.Marshal(map[string]string{"profile_id": "mock-trf-inbox"})
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/results/scan", bytes.NewReader(scanBody)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("scan API: %d %s", recorder.Code, recorder.Body.String())
	}
	var scanView engine.WorkspaceView
	if err := json.Unmarshal(recorder.Body.Bytes(), &scanView); err != nil {
		t.Fatal(err)
	}
	if len(scanView.ExternalReports) != 2 || scanView.ExternalReports[0].SemanticTraceAvailable {
		t.Fatalf("scan API result incorrect: %+v", scanView.ExternalReports)
	}
}

func TestSlice007ProcedureAPIs(t *testing.T) {
	workspace, err := engine.NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	webFS, _ := fs.Sub(bundle.Bundle, "web")
	handler := New(workspace, webFS).Handler()
	body, _ := json.Marshal(engine.ExtractProcedureRequest{CardIDs: []string{"card-open-status", "card-open-details", "card-return-status", "card-return-main"}, ProcedureID: "procedure-api-cycle", Name: "API Cycle", Revision: "1.0.0", Mode: "replace_with_call"})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/procedures/extract", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("extract: %d %s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Workspace engine.WorkspaceView `json:"workspace"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Workspace.Invocations) != 1 {
		t.Fatal("invocation missing")
	}
	call := payload.Workspace.Test.Cards[1]
	body, _ = json.Marshal(map[string]string{"call_card_id": call.ID})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/procedures/duplicate-call", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("duplicate: %d %s", rec.Code, rec.Body.String())
	}
	body, _ = json.Marshal(map[string]string{"profile_id": "mock-local-pass"})
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/run", bytes.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("run: %d %s", rec.Code, rec.Body.String())
	}
	var view engine.WorkspaceView
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatal(err)
	}
	if view.Result == nil || len(view.Result.Calls) != 2 {
		t.Fatalf("call results missing: %+v", view.Result)
	}
}

func TestSlice008MigrationAPIsImportPromoteAndUndo(t *testing.T) {
	workspace, err := engine.NewWorkspace(bundle.Bundle, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	webFS, err := fs.Sub(bundle.Bundle, "web")
	if err != nil {
		t.Fatal(err)
	}
	handler := New(workspace, webFS).Handler()
	body, _ := json.Marshal(map[string]string{"adapter_id": "mocklegacy", "filename": "demo-legacy-procedure.xml"})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/migration/import", bytes.NewReader(body)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("import API: %d %s", recorder.Code, recorder.Body.String())
	}
	var imported engine.WorkspaceView
	if err := json.Unmarshal(recorder.Body.Bytes(), &imported); err != nil {
		t.Fatal(err)
	}
	if imported.Migration.Record == nil || len(imported.Test.Cards) != 6 {
		t.Fatalf("bad imported view: %+v", imported.Migration)
	}
	ids := []string{imported.Test.Cards[1].ID, imported.Test.Cards[2].ID, imported.Test.Cards[3].ID, imported.Test.Cards[4].ID}
	candidateBody, _ := json.Marshal(map[string]interface{}{"card_ids": ids, "name": "Open Status Page"})
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/migration/candidate", bytes.NewReader(candidateBody)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("candidate API: %d %s", recorder.Code, recorder.Body.String())
	}
	var candidatePayload struct {
		Workspace engine.WorkspaceView     `json:"workspace"`
		Candidate model.MigrationCandidate `json:"candidate"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &candidatePayload); err != nil {
		t.Fatal(err)
	}
	promoteBody, _ := json.Marshal(map[string]interface{}{"candidate_id": candidatePayload.Candidate.ID, "name": candidatePayload.Candidate.Name, "operations": candidatePayload.Candidate.Operations})
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/migration/promote", bytes.NewReader(promoteBody)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("promote API: %d %s", recorder.Code, recorder.Body.String())
	}
	var promoted engine.WorkspaceView
	if err := json.Unmarshal(recorder.Body.Bytes(), &promoted); err != nil {
		t.Fatal(err)
	}
	if len(promoted.Migration.Comparisons) != 1 || promoted.Test.Cards[1].Type != "display_interaction" {
		t.Fatalf("promotion missing: %+v", promoted.Migration)
	}
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/migration/undo", bytes.NewReader([]byte(`{}`))))
	if recorder.Code != http.StatusOK {
		t.Fatalf("undo API: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestStaticUIContainsSlice008MigrationSurfaces(t *testing.T) {
	content, err := fs.ReadFile(bundle.Bundle, "web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	for _, required := range []string{"Imported Atomic Migration", "Migration Workspace", "Import Immutable Source", "Create Candidate Interaction", "Promote Candidate Interaction", "migrationTaskBar"} {
		if !strings.Contains(text, required) {
			t.Fatalf("Slice 008 migration surface missing %q", required)
		}
	}
	js, err := fs.ReadFile(bundle.Bundle, "web/app.js")
	if err != nil {
		t.Fatal(err)
	}
	jsText := string(js)
	for _, required := range []string{"/api/migration/import", "/api/migration/candidate", "/api/migration/promote", "/api/migration/undo", "Physical fidelity", "renderMigrationWorkspace", "renderMigrationTaskBar", "Go to imported cards", "Go to migration record", "human-confirmed candidate"} {
		if !strings.Contains(strings.ToLower(jsText), strings.ToLower(required)) {
			t.Fatalf("Slice 008 migration workflow missing %q", required)
		}
	}
}
