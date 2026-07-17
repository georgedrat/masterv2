package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"

	"vector2/internal/engine"
	"vector2/internal/intent"
)

type Server struct {
	workspace *engine.Workspace
	webFS     fs.FS
}

func New(workspace *engine.Workspace, webFS fs.FS) *Server {
	return &Server{workspace: workspace, webFS: webFS}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/workspace", s.handleWorkspace)
	mux.HandleFunc("/api/raw", s.handleRaw)
	mux.HandleFunc("/api/patch", s.handlePatch)
	mux.HandleFunc("/api/patches/preview", s.handlePatchPreview)
	mux.HandleFunc("/api/patches/apply", s.handlePatchApply)
	mux.HandleFunc("/api/operation", s.handleOperation)
	mux.HandleFunc("/api/run", s.handleRun)
	mux.HandleFunc("/api/results/scan", s.handleResultScan)
	mux.HandleFunc("/api/procedures/extract", s.handleProcedureExtract)
	mux.HandleFunc("/api/procedures/duplicate-call", s.handleDuplicateCall)
	mux.HandleFunc("/api/procedures/undo", s.handleProcedureUndo)
	mux.HandleFunc("/api/migration/import", s.handleMigrationImport)
	mux.HandleFunc("/api/migration/candidate", s.handleMigrationCandidate)
	mux.HandleFunc("/api/migration/promote", s.handleMigrationPromote)
	mux.HandleFunc("/api/migration/undo", s.handleMigrationUndo)
	mux.HandleFunc("/api/reset", s.handleReset)
	mux.HandleFunc("/api/configuration/package", s.handleConfigurationPackage)
	mux.HandleFunc("/api/configuration/package/preview", s.handleConfigurationPackagePreview)
	mux.HandleFunc("/api/configuration/package/apply", s.handleConfigurationPackageApply)
	mux.HandleFunc("/api/configuration/reload", s.handleConfigurationReload)
	mux.HandleFunc("/api/configuration/reset", s.handleConfigurationReset)
	mux.Handle("/", http.FileServer(http.FS(s.webFS)))
	return requestLogger(mux)
}

func (s *Server) handleWorkspace(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	writeJSON(w, http.StatusOK, s.workspace.View())
}

func (s *Server) handleRaw(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	view, err := s.workspace.UpdateRaw(request.Text)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handlePatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request struct {
		EntityID  string `json:"entity_id"`
		Field     string `json:"field"`
		Value     string `json:"value"`
		Multiline bool   `json:"multiline"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if request.EntityID == "" || request.Field == "" {
		writeError(w, http.StatusBadRequest, "entity_id and field are required")
		return
	}
	view, err := s.workspace.PatchField(request.EntityID, request.Field, request.Value, request.Multiline)
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handlePatchPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request struct {
		Patches []intent.FieldPatch `json:"patches"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	preview, view, err := s.workspace.PreviewPatches(request.Patches)
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"preview": preview, "workspace": view})
}

func (s *Server) handlePatchApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request struct {
		BaseHash string              `json:"base_hash"`
		Patches  []intent.FieldPatch `json:"patches"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	view, err := s.workspace.ApplyPatches(request.BaseHash, request.Patches)
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleOperation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request struct {
		Action      string                  `json:"action"`
		CardID      string                  `json:"card_id"`
		OperationID string                  `json:"operation_id"`
		Kind        string                  `json:"kind"`
		Role        string                  `json:"role"`
		Position    string                  `json:"position"`
		Fields      []intent.OperationField `json:"fields"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	switch request.Action {
	case "add":
		if request.CardID == "" || request.Kind == "" || request.Role == "" {
			writeError(w, http.StatusBadRequest, "card_id, kind, and role are required")
			return
		}
		view, operationID, err := s.workspace.AddOperation(request.CardID, request.Kind, request.Role, request.Position, request.Fields)
		if err != nil {
			writeErrorWithView(w, http.StatusConflict, err.Error(), view)
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"workspace": view, "operation_id": operationID})
	case "delete":
		if request.OperationID == "" {
			writeError(w, http.StatusBadRequest, "operation_id is required")
			return
		}
		view, err := s.workspace.DeleteOperation(request.OperationID)
		if err != nil {
			writeErrorWithView(w, http.StatusConflict, err.Error(), view)
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"workspace": view})
	case "relocate":
		if request.OperationID == "" || request.Role == "" || request.Position == "" {
			writeError(w, http.StatusBadRequest, "operation_id, role, and position are required")
			return
		}
		view, err := s.workspace.RelocateOperation(request.OperationID, request.Role, request.Position)
		if err != nil {
			writeErrorWithView(w, http.StatusConflict, err.Error(), view)
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{"workspace": view})
	default:
		writeError(w, http.StatusBadRequest, "action must be add, delete, or relocate")
	}
}

func (s *Server) handleProcedureExtract(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request engine.ExtractProcedureRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	view, procedure, err := s.workspace.ExtractProcedure(request)
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"workspace": view, "procedure": procedure})
}
func (s *Server) handleDuplicateCall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request struct {
		CallCardID string `json:"call_card_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	view, id, err := s.workspace.DuplicateCall(request.CallCardID)
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"workspace": view, "call_card_id": id})
}
func (s *Server) handleProcedureUndo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	view, err := s.workspace.UndoLastRefactor()
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleMigrationImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request engine.ImportLegacyRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	view, err := s.workspace.ImportLegacy(request)
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleMigrationCandidate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request engine.BuildMigrationCandidateRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	view, candidate, err := s.workspace.BuildMigrationCandidate(request)
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"workspace": view, "candidate": candidate})
}

func (s *Server) handleMigrationPromote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request engine.PromoteMigrationRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	view, err := s.workspace.PromoteMigrationCandidate(request)
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleMigrationUndo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	view, err := s.workspace.UndoMigrationPromotion()
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleConfigurationPackage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	view, err := s.workspace.PackageSource(r.URL.Query().Get("id"))
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleConfigurationPackagePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request struct {
		PackageID string `json:"package_id"`
		Text      string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	change, err := s.workspace.PreviewPackage(request.PackageID, request.Text)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, change)
}

func (s *Server) handleConfigurationPackageApply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request struct {
		PackageID string `json:"package_id"`
		BaseHash  string `json:"base_hash"`
		Text      string `json:"text"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	view, change, err := s.workspace.ApplyPackage(request.PackageID, request.BaseHash, request.Text)
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"workspace": view, "change": change})
}

func (s *Server) handleConfigurationReload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	view, err := s.workspace.ReloadConfiguration()
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleConfigurationReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	view, err := s.workspace.ResetConfiguration()
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request struct {
		ProfileID string `json:"profile_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	view, err := s.workspace.RunProfile(request.ProfileID)
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleResultScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var request struct {
		ProfileID string `json:"profile_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	view, err := s.workspace.ScanExternalResults(request.ProfileID)
	if err != nil {
		writeErrorWithView(w, http.StatusConflict, err.Error(), view)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) handleReset(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	view, err := s.workspace.Reset()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]interface{}{"error": message})
}

func writeErrorWithView(w http.ResponseWriter, status int, message string, view engine.WorkspaceView) {
	writeJSON(w, status, map[string]interface{}{"error": message, "workspace": view})
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func ListenAndServe(addr string, handler http.Handler) error {
	log.Printf("Vector 2 Slice 008 is available at http://%s", addr)
	return fmt.Errorf("server stopped: %w", http.ListenAndServe(addr, handler))
}
