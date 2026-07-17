package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"vector2/internal/compiler"
	"vector2/internal/config"
	"vector2/internal/model"
	"vector2/internal/results"
)

func (w *Workspace) RunProfile(profileID string) (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.parseValid || hasErrors(w.analysis.Diagnostics) || w.lastValidDoc == nil {
		return w.viewLocked(), fmt.Errorf("the test cannot run while blocking diagnostics remain")
	}
	profile := w.registry.RunProfiles.FindRunProfile(profileID)
	if profile == nil {
		return w.viewLocked(), fmt.Errorf("run profile %q was not found", profileID)
	}
	adapter, ok := w.registry.Adapters[profile.AdapterID]
	if !ok {
		return w.viewLocked(), fmt.Errorf("run profile %s references unavailable adapter %s", profile.ID, profile.AdapterID)
	}
	compilation := compiler.CompileWithProcedures(w.lastValidDoc, w.analysis.Operations, adapter, w.procedures, w.analysis.Invocations)
	compilation.RegistryHash = w.registry.RegistryHash
	compilation.ConfigurationHash = w.registry.ConfigurationHash
	for _, rec := range w.registry.PackageRecords {
		compilation.Packages = append(compilation.Packages, model.PackageSnapshot{ID: rec.ID, Type: rec.Type, Version: rec.Version, SchemaVersion: rec.SchemaVersion, Hash: rec.Hash})
	}
	if hasErrors(compilation.Diagnostics) {
		return w.viewLocked(), fmt.Errorf("selected run profile cannot compile while adapter diagnostics remain")
	}

	started := time.Now().UTC()
	runID := "run-" + started.Format("20060102T150405.000000000Z")
	runDir := filepath.Join(w.workspaceDir, "runs", sanitize(runID))
	if err := os.MkdirAll(runDir, 0755); err != nil {
		return w.viewLocked(), err
	}
	artifactName := profile.ArtifactFilename
	if artifactName == "" {
		artifactName = "generated-artifact.xml"
	}
	artifactPath := filepath.Join(runDir, artifactName)
	rawPath := filepath.Join(runDir, "raw-result.json")
	normalizedPath := filepath.Join(runDir, "normalized-result.json")
	compilePath := filepath.Join(runDir, "compilation.json")
	if err := os.WriteFile(artifactPath, []byte(compilation.XML), 0644); err != nil {
		return w.viewLocked(), err
	}
	compileData, _ := json.MarshalIndent(compilation, "", "  ")
	if err := os.WriteFile(compilePath, compileData, 0644); err != nil {
		return w.viewLocked(), err
	}

	raw, err := results.BuildFakeEvidence(compilation, adapter, profile.Fixture)
	if err != nil {
		return w.viewLocked(), err
	}
	if err := os.WriteFile(rawPath, raw, 0644); err != nil {
		return w.viewLocked(), err
	}
	completed := time.Now().UTC()
	packageHash := ""
	if record := w.registry.FindPackage(w.registry.RunProfiles.ID); record != nil {
		packageHash = record.Hash
	}
	record := model.RunRecord{
		RunID: runID, SourceType: "vector_run", Profile: model.RunProfileSnapshot{ID: profile.ID, Name: profile.Name, AdapterID: profile.AdapterID, Executor: profile.Executor, Fixture: profile.Fixture, TimeoutMS: profile.TimeoutMS, ArtifactFilename: artifactName, Environment: copyStringMap(profile.Environment), PackageHash: packageHash},
		StartedAt: started.Format(time.RFC3339Nano), CompletedAt: completed.Format(time.RFC3339Nano), DurationMS: int(completed.Sub(started).Milliseconds()), ExecutionStatus: "COMPLETE", CompilationHash: compilation.ArtifactHash, ArtifactHash: compilation.ArtifactHash, ConfigurationHash: compilation.ConfigurationHash, GeneratedArtifact: artifactPath, RawEvidencePath: rawPath, NormalizedPath: normalizedPath, NormalizationID: results.NormalizationID,
	}
	runResult, err := results.NormalizeWithProcedures(raw, compilation, w.lastValidDoc, adapter, w.registry.Cards, record, w.procedures, w.analysis.Invocations)
	if err != nil {
		return w.viewLocked(), err
	}
	normalizedData, _ := json.MarshalIndent(runResult, "", "  ")
	if err := os.WriteFile(normalizedPath, normalizedData, 0644); err != nil {
		return w.viewLocked(), err
	}
	recordData, _ := json.MarshalIndent(runResult.Run, "", "  ")
	_ = os.WriteFile(filepath.Join(runDir, "run-record.json"), recordData, 0644)
	w.result = &runResult
	return w.viewLocked(), nil
}

func (w *Workspace) ScanExternalResults(profileID string) (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	profile := w.registry.RunProfiles.FindDiscoveryProfile(profileID)
	if profile == nil {
		return w.viewLocked(), fmt.Errorf("result discovery profile %q was not found", profileID)
	}
	adapter, ok := w.registry.Adapters[profile.AdapterID]
	if !ok {
		return w.viewLocked(), fmt.Errorf("discovery profile references unavailable adapter %s", profile.AdapterID)
	}
	reports, err := results.ScanExternalArtifacts(w.workspaceDir, *profile, adapter)
	if err != nil {
		return w.viewLocked(), err
	}
	w.externalReports = reports
	dir := filepath.Join(w.workspaceDir, "external-reports")
	_ = os.MkdirAll(dir, 0755)
	data, _ := json.MarshalIndent(reports, "", "  ")
	_ = os.WriteFile(filepath.Join(dir, "latest-scan.json"), data, 0644)
	return w.viewLocked(), nil
}

func copyStringMap(source map[string]string) map[string]string {
	if source == nil {
		return nil
	}
	out := map[string]string{}
	for k, v := range source {
		out[k] = v
	}
	return out
}

var _ config.RunProfile
