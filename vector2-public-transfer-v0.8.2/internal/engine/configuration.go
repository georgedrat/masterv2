package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"vector2/internal/compiler"
	"vector2/internal/config"
	"vector2/internal/model"
)

type ConfigurationView struct {
	Status            string                 `json:"status"`
	EngineAPI         string                 `json:"engine_api"`
	RegistryHash      string                 `json:"registry_hash"`
	ConfigurationHash string                 `json:"configuration_hash"`
	Editable          bool                   `json:"editable"`
	AssetRoot         string                 `json:"asset_root,omitempty"`
	ResolutionOrder   []string               `json:"resolution_order"`
	Packages          []config.PackageRecord `json:"packages"`
	Diagnostics       []config.Diagnostic    `json:"diagnostics,omitempty"`
}

type PackageSourceView struct {
	Package  config.PackageRecord `json:"package"`
	Text     string               `json:"text"`
	Hash     string               `json:"hash"`
	Editable bool                 `json:"editable"`
}

type ConfigurationChange struct {
	Valid         bool                   `json:"valid"`
	PackageID     string                 `json:"package_id"`
	BaseHash      string                 `json:"base_hash"`
	CandidateHash string                 `json:"candidate_hash"`
	RegistryHash  string                 `json:"registry_hash,omitempty"`
	Diagnostics   []config.Diagnostic    `json:"diagnostics,omitempty"`
	Packages      []config.PackageRecord `json:"packages,omitempty"`
}

func (w *Workspace) configurationViewLocked() ConfigurationView {
	return ConfigurationView{
		Status: w.configStatus, EngineAPI: config.EngineAPI, RegistryHash: w.registry.RegistryHash, ConfigurationHash: w.registry.ConfigurationHash,
		Editable: w.assetRoot != "", AssetRoot: w.assetRoot, ResolutionOrder: append([]string(nil), w.registry.ResolutionOrder...),
		Packages: append([]config.PackageRecord(nil), w.registry.PackageRecords...), Diagnostics: append(append([]config.Diagnostic(nil), w.registry.Diagnostics...), w.configDiags...),
	}
}

func (w *Workspace) PackageSource(id string) (PackageSourceView, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	record := w.registry.FindPackage(id)
	if record == nil {
		return PackageSourceView{}, fmt.Errorf("package %q is not active", id)
	}
	return PackageSourceView{Package: *record, Text: w.registry.PackageContent[id], Hash: record.Hash, Editable: w.assetRoot != ""}, nil
}

func (w *Workspace) PreviewPackage(id, text string) (ConfigurationChange, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.previewPackageLocked(id, text)
}

func (w *Workspace) previewPackageLocked(id, text string) (ConfigurationChange, error) {
	record := w.registry.FindPackage(id)
	if record == nil {
		return ConfigurationChange{}, fmt.Errorf("package %q is not active", id)
	}
	entry := w.registry.PackageEntryPath[id]
	candidate, err := config.LoadWithOverrides(w.assetFS, "configs", map[string][]byte{entry: []byte(text)})
	change := ConfigurationChange{PackageID: id, BaseHash: record.Hash, CandidateHash: hashText(text)}
	if err != nil {
		change.Valid = false
		change.Diagnostics = config.DiagnosticsFromError(err)
		return change, nil
	}
	change.Valid = true
	change.RegistryHash = candidate.RegistryHash
	change.Diagnostics = append([]config.Diagnostic(nil), candidate.Diagnostics...)
	change.Packages = append([]config.PackageRecord(nil), candidate.PackageRecords...)
	return change, nil
}

func (w *Workspace) ApplyPackage(id, baseHash, text string) (WorkspaceView, ConfigurationChange, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.assetRoot == "" {
		return w.viewLocked(), ConfigurationChange{}, fmt.Errorf("configuration is embedded and read-only")
	}
	record := w.registry.FindPackage(id)
	if record == nil {
		return w.viewLocked(), ConfigurationChange{}, fmt.Errorf("package %q is not active", id)
	}
	if baseHash == "" || baseHash != record.Hash {
		return w.viewLocked(), ConfigurationChange{}, fmt.Errorf("package changed after it was opened; reload the package source")
	}
	change, err := w.previewPackageLocked(id, text)
	if err != nil {
		return w.viewLocked(), change, err
	}
	if !change.Valid {
		w.configStatus = "candidate_rejected"
		w.configDiags = change.Diagnostics
		return w.viewLocked(), change, nil
	}
	entry := w.registry.PackageEntryPath[id]
	candidate, err := config.LoadWithOverrides(w.assetFS, "configs", map[string][]byte{entry: []byte(text)})
	if err != nil {
		return w.viewLocked(), change, err
	}
	filename := filepath.Join(w.assetRoot, filepath.FromSlash(entry))
	if err := atomicWrite(filename, []byte(text)); err != nil {
		return w.viewLocked(), change, err
	}
	w.activateRegistryLocked(candidate)
	return w.viewLocked(), change, nil
}

func (w *Workspace) ReloadConfiguration() (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	candidate, err := config.Load(w.assetFS, "configs")
	if err != nil {
		w.configStatus = "candidate_rejected"
		w.configDiags = config.DiagnosticsFromError(err)
		return w.viewLocked(), nil
	}
	w.activateRegistryLocked(candidate)
	return w.viewLocked(), nil
}

func (w *Workspace) ResetConfiguration() (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.assetRoot == "" {
		return w.viewLocked(), fmt.Errorf("configuration is embedded and read-only")
	}
	source := filepath.Join(w.assetRoot, "config-baseline")
	if info, err := os.Stat(source); err != nil || !info.IsDir() {
		return w.viewLocked(), fmt.Errorf("configuration baseline is unavailable")
	}
	target := filepath.Join(w.assetRoot, "configs")
	if err := os.RemoveAll(target); err != nil {
		return w.viewLocked(), err
	}
	if err := copyDirectory(source, target); err != nil {
		return w.viewLocked(), err
	}
	candidate, err := config.Load(w.assetFS, "configs")
	if err != nil {
		return w.viewLocked(), err
	}
	w.activateRegistryLocked(candidate)
	return w.viewLocked(), nil
}

func (w *Workspace) activateRegistryLocked(candidate *config.RegistryData) {
	w.registry = candidate
	w.configStatus = "active"
	w.configDiags = nil
	w.result = nil
	if w.lastValidDoc == nil {
		return
	}
	w.analysis = Analyze(w.lastValidDoc, w.registry)
	adapter, exists := w.registry.Adapters[w.adapterID]
	if !exists {
		w.compilation = model.Compilation{Diagnostics: []model.Diagnostic{{Stage: "adapter", Severity: "error", Message: "selected adapter is not loaded"}}}
		return
	}
	w.compilation = compiler.CompileWithProcedures(w.lastValidDoc, w.analysis.Operations, adapter, w.procedures, w.analysis.Invocations)
	w.attachConfigurationSnapshotLocked()
	_ = w.persistCompilationLocked()
}

func (w *Workspace) attachConfigurationSnapshotLocked() {
	w.compilation.RegistryHash = w.registry.RegistryHash
	w.compilation.ConfigurationHash = w.registry.ConfigurationHash
	w.compilation.Packages = nil
	for _, record := range w.registry.PackageRecords {
		w.compilation.Packages = append(w.compilation.Packages, model.PackageSnapshot{ID: record.ID, Type: record.Type, Version: record.Version, SchemaVersion: record.SchemaVersion, Hash: record.Hash})
	}
}

func atomicWrite(filename string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(filename), ".vector-config-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer os.Remove(name)
	if _, err = temp.Write(content); err != nil {
		temp.Close()
		return err
	}
	if err = temp.Close(); err != nil {
		return err
	}
	return os.Rename(name, filename)
}
func hashText(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}
func copyDirectory(source, target string) error {
	return filepath.Walk(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		dest := filepath.Join(target, rel)
		if info.IsDir() {
			return os.MkdirAll(dest, info.Mode())
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode())
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(out, in)
		closeErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
}

var _ fs.FS
