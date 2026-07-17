package engine

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"vector2/internal/compiler"
	"vector2/internal/config"
	"vector2/internal/intent"
	"vector2/internal/model"
)

type DocumentView struct {
	Text            string             `json:"text"`
	ParseStatus     string             `json:"parse_status"`
	SyncState       string             `json:"sync_state"`
	VisualStale     bool               `json:"visual_stale"`
	Diagnostics     []model.Diagnostic `json:"diagnostics"`
	IntentPath      string             `json:"intent_path"`
	CurrentHash     string             `json:"current_hash"`
	LastValidText   string             `json:"last_valid_text"`
	LastValidHash   string             `json:"last_valid_hash"`
	LastValidPath   string             `json:"last_valid_path"`
	StructuredEdits bool               `json:"structured_edits_enabled"`
}

type workspaceDefaults struct {
	IntentFile         string `json:"intent_file"`
	AdapterID          string `json:"adapter_id"`
	RunProfileID       string `json:"run_profile_id"`
	DiscoveryProfileID string `json:"discovery_profile_id"`
}

type WorkspaceView struct {
	Document          DocumentView                    `json:"document"`
	ModelStatus       string                          `json:"model_status"`
	Test              *model.TestDocument             `json:"test"`
	Platform          config.Platform                 `json:"platform"`
	CardStates        []model.CardState               `json:"card_states"`
	AnalysisOps       []model.BoundOperation          `json:"semantic_operations"`
	Compilation       model.Compilation               `json:"compilation"`
	Result            *model.RunResult                `json:"result,omitempty"`
	Packages          []config.PackageRecord          `json:"packages"`
	Configuration     ConfigurationView               `json:"configuration"`
	RunProfiles       []config.RunProfile             `json:"run_profiles"`
	DiscoveryProfiles []config.ResultDiscoveryProfile `json:"discovery_profiles"`
	ExternalReports   []model.ExternalArtifactReport  `json:"external_reports"`
	Procedures        []model.ProcedureDefinition     `json:"procedures"`
	Invocations       []model.ProcedureInvocation     `json:"procedure_invocations"`
	CanUndoRefactor   bool                            `json:"can_undo_refactor"`
	DefaultRunProfile string                          `json:"default_run_profile"`
	DefaultDiscovery  string                          `json:"default_discovery_profile"`
	CanRun            bool                            `json:"can_run"`
	Migration         model.MigrationWorkspaceView    `json:"migration"`
}

type Workspace struct {
	mu                      sync.RWMutex
	registry                *config.RegistryData
	assetFS                 fs.FS
	assetRoot               string
	workspaceDir            string
	procedureDir            string
	refactorDir             string
	migrationDir            string
	legacyInboxDir          string
	activeAdapterPath       string
	intentPath              string
	lastValidPath           string
	text                    string
	parseValid              bool
	parseDiags              []model.Diagnostic
	lastValidText           string
	lastValidHash           string
	lastValidDoc            *model.TestDocument
	analysis                Analysis
	compilation             model.Compilation
	result                  *model.RunResult
	externalReports         []model.ExternalArtifactReport
	procedures              map[string]model.ProcedureDefinition
	lastRefactor            *RefactorRecord
	migration               *model.MigrationRecord
	migrationCandidate      *model.MigrationCandidate
	lastPromotion           *MigrationPromotionRefactor
	adapterID               string
	defaultAdapterID        string
	defaultRunProfileID     string
	defaultDiscoveryProfile string
	configStatus            string
	configDiags             []config.Diagnostic
}

func NewWorkspace(assetFS fs.FS, workspaceDir string) (*Workspace, error) {
	return newWorkspace(assetFS, "", workspaceDir)
}

func NewWorkspaceFromDirectory(assetRoot, workspaceDir string) (*Workspace, error) {
	return newWorkspace(os.DirFS(assetRoot), assetRoot, workspaceDir)
}

func newWorkspace(assetFS fs.FS, assetRoot, workspaceDir string) (*Workspace, error) {
	registry, err := config.Load(assetFS, "configs")
	if err != nil {
		return nil, err
	}
	defaultsBytes, err := fs.ReadFile(assetFS, "defaults/workspace.json")
	if err != nil {
		return nil, fmt.Errorf("load workspace defaults: %w", err)
	}
	var defaults workspaceDefaults
	if err := json.Unmarshal(defaultsBytes, &defaults); err != nil {
		return nil, fmt.Errorf("parse workspace defaults: %w", err)
	}
	if defaults.IntentFile == "" || defaults.AdapterID == "" || defaults.RunProfileID == "" || defaults.DiscoveryProfileID == "" {
		return nil, fmt.Errorf("workspace defaults require intent_file, adapter_id, run_profile_id, and discovery_profile_id")
	}

	testsDir := filepath.Join(workspaceDir, "tests")
	snapshotsDir := filepath.Join(workspaceDir, "snapshots")
	trfDir := filepath.Join(workspaceDir, "trf-inbox")
	procedureDir := filepath.Join(workspaceDir, "procedures")
	refactorDir := filepath.Join(workspaceDir, "refactors")
	migrationDir := filepath.Join(workspaceDir, "migrations")
	legacyInboxDir := filepath.Join(workspaceDir, "legacy-inbox")
	if err := os.MkdirAll(testsDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(snapshotsDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(trfDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(procedureDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(refactorDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(migrationDir, 0755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(legacyInboxDir, 0755); err != nil {
		return nil, err
	}
	_ = seedDefaultDirectory(assetFS, "defaults/trf-inbox", trfDir)
	_ = seedDefaultDirectory(assetFS, "defaults/legacy-inbox", legacyInboxDir)
	intentPath := filepath.Join(testsDir, defaults.IntentFile)
	if _, err := os.Stat(intentPath); os.IsNotExist(err) {
		defaultText, readErr := fs.ReadFile(assetFS, "defaults/"+defaults.IntentFile)
		if readErr != nil {
			return nil, readErr
		}
		if writeErr := os.WriteFile(intentPath, defaultText, 0644); writeErr != nil {
			return nil, writeErr
		}
	}
	content, err := os.ReadFile(intentPath)
	if err != nil {
		return nil, err
	}

	workspace := &Workspace{
		registry:                registry,
		assetFS:                 assetFS,
		assetRoot:               assetRoot,
		configStatus:            "active",
		workspaceDir:            workspaceDir,
		procedureDir:            procedureDir,
		refactorDir:             refactorDir,
		migrationDir:            migrationDir,
		legacyInboxDir:          legacyInboxDir,
		activeAdapterPath:       filepath.Join(workspaceDir, "active-adapter.json"),
		intentPath:              intentPath,
		lastValidPath:           filepath.Join(snapshotsDir, "last-valid-"+defaults.IntentFile),
		text:                    string(content),
		adapterID:               defaults.AdapterID,
		defaultAdapterID:        defaults.AdapterID,
		defaultRunProfileID:     defaults.RunProfileID,
		defaultDiscoveryProfile: defaults.DiscoveryProfileID,
	}
	if err := workspace.loadProceduresLocked(); err != nil {
		return nil, err
	}
	if err := workspace.loadLastRefactorLocked(); err != nil {
		return nil, err
	}
	if err := workspace.loadMigrationLocked(); err != nil {
		return nil, err
	}
	if err := workspace.loadActiveAdapterLocked(); err != nil {
		return nil, err
	}
	if err := workspace.initializeLocked(); err != nil {
		return nil, err
	}
	return workspace, nil
}

func (w *Workspace) initializeLocked() error {
	parsed, valid := intent.Parse(w.text)
	w.parseValid = valid
	w.parseDiags = parsed.Diagnostics
	if valid {
		w.acceptParsedLocked(parsed, w.text, false)
		return nil
	}

	snapshot, err := os.ReadFile(w.lastValidPath)
	if err != nil {
		return fmt.Errorf("canonical intent is invalid and no last-valid snapshot is available: %v", w.parseDiags)
	}
	snapshotDoc, snapshotValid := intent.Parse(string(snapshot))
	if !snapshotValid {
		return fmt.Errorf("canonical intent and last-valid snapshot are both invalid")
	}
	w.acceptParsedLocked(snapshotDoc, string(snapshot), true)
	return nil
}

func (w *Workspace) View() WorkspaceView {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.viewLocked()
}

func (w *Workspace) UpdateRaw(text string) (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.text = text
	if err := os.WriteFile(w.intentPath, []byte(text), 0644); err != nil {
		return WorkspaceView{}, err
	}
	w.refreshLocked()
	return w.viewLocked(), nil
}

func (w *Workspace) PreviewPatches(patches []intent.FieldPatch) (intent.PatchPreview, WorkspaceView, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	preview, err := intent.PreviewFieldPatches(w.text, patches)
	return preview, w.viewLocked(), err
}

func (w *Workspace) ApplyPatches(baseHash string, patches []intent.FieldPatch) (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if baseHash == "" || baseHash != intent.TextHash(w.text) {
		return w.viewLocked(), fmt.Errorf("canonical intent changed after preview; create a new focused patch preview")
	}
	preview, err := intent.PreviewFieldPatches(w.text, patches)
	if err != nil {
		return w.viewLocked(), err
	}
	w.text = preview.ResultText
	if err := os.WriteFile(w.intentPath, []byte(w.text), 0644); err != nil {
		return WorkspaceView{}, err
	}
	w.refreshLocked()
	return w.viewLocked(), nil
}

func (w *Workspace) PatchField(entityID, field, value string, multiline bool) (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	patched, err := intent.PatchField(w.text, entityID, field, value, multiline)
	if err != nil {
		return w.viewLocked(), err
	}
	w.text = patched
	if err := os.WriteFile(w.intentPath, []byte(patched), 0644); err != nil {
		return WorkspaceView{}, err
	}
	w.refreshLocked()
	return w.viewLocked(), nil
}

func (w *Workspace) AddOperation(cardID, kind, role, position string, fields []intent.OperationField) (WorkspaceView, string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.parseValid {
		return w.viewLocked(), "", fmt.Errorf("raw intent is unparseable; structured edits are disabled until it is repaired")
	}
	if w.lastValidDoc == nil {
		return w.viewLocked(), "", fmt.Errorf("no valid semantic model is available")
	}
	card := w.lastValidDoc.FindCard(cardID)
	if card == nil {
		return w.viewLocked(), "", fmt.Errorf("card %q was not found", cardID)
	}
	cardDef := w.registry.Cards.FindCard(card.Type)
	if cardDef == nil || !contains(cardDef.AllowedOperations, kind) {
		return w.viewLocked(), "", fmt.Errorf("operation %q is not allowed in card type %q", kind, card.Type)
	}
	if w.registry.Operations.FindOperation(kind) == nil {
		return w.viewLocked(), "", fmt.Errorf("operation kind %q is not registered", kind)
	}
	patched, operationID, err := intent.AddOperation(w.text, cardID, kind, role, position, fields)
	if err != nil {
		return w.viewLocked(), "", err
	}
	w.text = patched
	if err := os.WriteFile(w.intentPath, []byte(patched), 0644); err != nil {
		return WorkspaceView{}, "", err
	}
	w.refreshLocked()
	return w.viewLocked(), operationID, nil
}

func (w *Workspace) DeleteOperation(operationID string) (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.parseValid {
		return w.viewLocked(), fmt.Errorf("raw intent is unparseable; structured edits are disabled until it is repaired")
	}
	patched, err := intent.DeleteOperation(w.text, operationID)
	if err != nil {
		return w.viewLocked(), err
	}
	w.text = patched
	if err := os.WriteFile(w.intentPath, []byte(patched), 0644); err != nil {
		return WorkspaceView{}, err
	}
	w.refreshLocked()
	return w.viewLocked(), nil
}

func (w *Workspace) RelocateOperation(operationID, role, position string) (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.parseValid {
		return w.viewLocked(), fmt.Errorf("raw intent is unparseable; structured edits are disabled until it is repaired")
	}
	patched, err := intent.RelocateOperation(w.text, operationID, role, position)
	if err != nil {
		return w.viewLocked(), err
	}
	w.text = patched
	if err := os.WriteFile(w.intentPath, []byte(patched), 0644); err != nil {
		return WorkspaceView{}, err
	}
	w.refreshLocked()
	return w.viewLocked(), nil
}

func (w *Workspace) Reset() (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	defaultText, err := fs.ReadFile(w.assetFS, "defaults/"+filepath.Base(w.intentPath))
	if err != nil {
		return WorkspaceView{}, err
	}
	w.text = string(defaultText)
	if err := os.WriteFile(w.intentPath, defaultText, 0644); err != nil {
		return WorkspaceView{}, err
	}
	w.result = nil
	entries, _ := os.ReadDir(w.procedureDir)
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(entry.Name()), ".v2p") {
			_ = os.Remove(filepath.Join(w.procedureDir, entry.Name()))
		}
	}
	w.procedures = map[string]model.ProcedureDefinition{}
	w.lastRefactor = nil
	_ = os.Remove(filepath.Join(w.refactorDir, "last-extraction.json"))
	_ = os.RemoveAll(w.migrationDir)
	_ = os.MkdirAll(w.migrationDir, 0755)
	w.migration = nil
	w.migrationCandidate = nil
	w.lastPromotion = nil
	w.adapterID = w.defaultAdapterID
	_ = w.persistActiveAdapterLocked()
	w.refreshLocked()
	return w.viewLocked(), nil
}

func (w *Workspace) RunFake() (WorkspaceView, error) {
	return w.RunProfile(w.defaultRunProfileID)
}

func (w *Workspace) refreshLocked() {
	parsed, valid := intent.Parse(w.text)
	w.parseValid = valid
	w.parseDiags = parsed.Diagnostics
	if !valid {
		return
	}
	w.acceptParsedLocked(parsed, w.text, false)
}

func (w *Workspace) acceptParsedLocked(parsed *model.TestDocument, source string, preserveResult bool) {
	w.lastValidDoc = parsed
	w.lastValidText = source
	w.lastValidHash = intent.TextHash(source)
	w.analysis = AnalyzeWithProcedures(parsed, w.registry, w.procedures)
	adapter, exists := w.registry.Adapters[w.adapterID]
	if !exists {
		w.compilation = model.Compilation{Diagnostics: []model.Diagnostic{{Stage: "adapter", Severity: "error", Message: "selected adapter is not loaded"}}}
		return
	}
	w.compilation = compiler.CompileWithProcedures(parsed, w.analysis.Operations, adapter, w.procedures, w.analysis.Invocations)
	w.attachConfigurationSnapshotLocked()
	if !preserveResult {
		w.result = nil
	}
	_ = os.WriteFile(w.lastValidPath, []byte(source), 0644)
	_ = w.persistCompilationLocked()
}

func (w *Workspace) viewLocked() WorkspaceView {
	parseStatus := "valid"
	syncState := "synchronized"
	visualStale := false
	if !w.parseValid {
		parseStatus = "invalid"
		syncState = "stale_last_valid"
		visualStale = true
	}
	modelStatus := "valid"
	if visualStale {
		modelStatus = "stale"
	} else if hasErrors(w.analysis.Diagnostics) || hasErrors(w.compilation.Diagnostics) {
		modelStatus = "invalid"
	}

	view := WorkspaceView{
		Document: DocumentView{
			Text:            w.text,
			ParseStatus:     parseStatus,
			SyncState:       syncState,
			VisualStale:     visualStale,
			Diagnostics:     w.parseDiags,
			IntentPath:      w.intentPath,
			CurrentHash:     intent.TextHash(w.text),
			LastValidText:   w.lastValidText,
			LastValidHash:   w.lastValidHash,
			LastValidPath:   w.lastValidPath,
			StructuredEdits: w.parseValid,
		},
		ModelStatus:       modelStatus,
		Test:              w.lastValidDoc,
		Platform:          w.analysis.Platform,
		CardStates:        w.analysis.CardStates,
		AnalysisOps:       w.analysis.Operations,
		Compilation:       w.compilation,
		Result:            w.result,
		Packages:          append([]config.PackageRecord(nil), w.registry.PackageRecords...),
		Configuration:     w.configurationViewLocked(),
		RunProfiles:       append([]config.RunProfile(nil), w.registry.RunProfiles.RunProfiles...),
		DiscoveryProfiles: append([]config.ResultDiscoveryProfile(nil), w.registry.RunProfiles.DiscoveryProfiles...),
		ExternalReports:   append([]model.ExternalArtifactReport(nil), w.externalReports...),
		Procedures:        sortedProcedures(w.procedures),
		Invocations:       append([]model.ProcedureInvocation(nil), w.analysis.Invocations...),
		CanUndoRefactor:   w.lastRefactor != nil,
		DefaultRunProfile: w.defaultRunProfileID,
		DefaultDiscovery:  w.defaultDiscoveryProfile,
		CanRun:            w.parseValid && !hasErrors(w.analysis.Diagnostics) && !hasErrors(w.compilation.Diagnostics),
		Migration:         w.migrationViewLocked(),
	}
	view.Compilation.Diagnostics = append(append([]model.Diagnostic{}, w.analysis.Diagnostics...), w.compilation.Diagnostics...)
	return view
}

func (w *Workspace) persistCompilationLocked() error {
	compileDir := filepath.Join(w.workspaceDir, "compile-records")
	if err := os.MkdirAll(compileDir, 0755); err != nil {
		return err
	}
	jsonData, err := json.MarshalIndent(w.compilation, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(compileDir, "latest.json"), jsonData, 0644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(compileDir, "latest.xml"), []byte(w.compilation.XML), 0644)
}

func seedDefaultDirectory(assetFS fs.FS, sourceDir, targetDir string) error {
	entries, err := fs.ReadDir(assetFS, sourceDir)
	if err != nil {
		return nil
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		target := filepath.Join(targetDir, entry.Name())
		if _, err := os.Stat(target); err == nil {
			continue
		}
		data, err := fs.ReadFile(assetFS, sourceDir+"/"+entry.Name())
		if err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0644); err != nil {
			return err
		}
	}
	return nil
}

func hasErrors(diagnostics []model.Diagnostic) bool {
	for _, diagnostic := range diagnostics {
		if strings.EqualFold(diagnostic.Severity, "error") {
			return true
		}
	}
	return false
}

func sanitize(value string) string {
	value = strings.ReplaceAll(value, ":", "-")
	value = strings.ReplaceAll(value, "/", "-")
	value = strings.ReplaceAll(value, "\\", "-")
	return value
}
