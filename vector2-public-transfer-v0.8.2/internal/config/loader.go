package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"
)

type LoadError struct{ Diagnostics []Diagnostic }

func (e *LoadError) Error() string {
	if len(e.Diagnostics) == 0 {
		return "configuration registry is invalid"
	}
	return e.Diagnostics[0].Message
}

func DiagnosticsFromError(err error) []Diagnostic {
	if typed, ok := err.(*LoadError); ok {
		return typed.Diagnostics
	}
	if err == nil {
		return nil
	}
	return []Diagnostic{{Severity: "error", Code: "CONFIG_LOAD", Message: err.Error()}}
}

func Load(fsys fs.FS, base string) (*RegistryData, error) {
	return LoadWithOverrides(fsys, base, nil)
}

// LoadWithOverrides validates a complete candidate registry while replacing
// selected files in memory. It is used for safe configuration previews.
func LoadWithOverrides(fsys fs.FS, base string, overrides map[string][]byte) (*RegistryData, error) {
	registryPath := path.Join(base, "registry.json")
	registryBytes, err := readBytes(fsys, registryPath, overrides)
	if err != nil {
		return nil, loadErr(Diagnostic{Severity: "error", Code: "REGISTRY_READ", Message: fmt.Sprintf("read registry: %v", err), File: registryPath})
	}
	var registry Registry
	if err := decodeStrict(registryBytes, &registry); err != nil {
		return nil, loadErr(Diagnostic{Severity: "error", Code: "REGISTRY_SCHEMA", Message: fmt.Sprintf("registry schema validation failed: %v", err), File: registryPath})
	}

	diagnostics := validateRegistryHeader(registry, registryPath)
	descriptors := map[string]PackageDescriptor{}
	registryIndex := map[string]int{}
	for index, descriptor := range registry.Packages {
		registryIndex[descriptor.ID] = index
		if previous, exists := descriptors[descriptor.ID]; exists {
			diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "DUPLICATE_PACKAGE", Message: fmt.Sprintf("duplicate package id %q (also declared as %s)", descriptor.ID, previous.Entry), PackageID: descriptor.ID, File: registryPath, Field: "packages.id"})
			continue
		}
		descriptors[descriptor.ID] = descriptor
		diagnostics = append(diagnostics, validateDescriptor(descriptor, registryPath)...)
	}
	order, dependencyDiagnostics := resolveOrder(registry.Packages, descriptors)
	diagnostics = append(diagnostics, dependencyDiagnostics...)
	if hasDiagnosticErrors(diagnostics) {
		return nil, &LoadError{Diagnostics: diagnostics}
	}

	data := &RegistryData{
		Registry: registry, Platforms: map[string]Platform{}, Adapters: map[string]Adapter{},
		PackageVersions: map[string]string{}, PackageEntryPath: map[string]string{},
		PackageContent: map[string]string{}, RegistryHash: hashBytes(registryBytes), ResolutionOrder: order,
	}
	loadedCardCatalog := false
	loadedOperationCatalog := false
	loadedRunProfiles := false
	for resolvedIndex, packageID := range order {
		descriptor := descriptors[packageID]
		entry := path.Join(base, descriptor.Entry)
		content, readErr := readBytes(fsys, entry, overrides)
		if readErr != nil {
			diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "PACKAGE_READ", Message: fmt.Sprintf("cannot read package %s: %v", packageID, readErr), PackageID: packageID, File: entry})
			continue
		}
		var metadata packageMetadata
		if err := json.Unmarshal(content, &metadata); err != nil {
			diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "PACKAGE_JSON", Message: fmt.Sprintf("package JSON is invalid: %v", err), PackageID: packageID, File: entry})
			continue
		}
		if metadata.ID != descriptor.ID {
			diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "PACKAGE_ID_MISMATCH", Message: fmt.Sprintf("descriptor id %q does not match package content id %q", descriptor.ID, metadata.ID), PackageID: packageID, File: entry, Field: "id"})
		}
		if metadata.Version != descriptor.Version {
			diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "PACKAGE_VERSION_MISMATCH", Message: fmt.Sprintf("descriptor version %q does not match package content version %q", descriptor.Version, metadata.Version), PackageID: packageID, File: entry, Field: "version"})
		}
		if metadata.SchemaVersion != descriptor.SchemaVersion {
			diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "PACKAGE_SCHEMA_MISMATCH", Message: fmt.Sprintf("descriptor schema version %q does not match package content schema version %q", descriptor.SchemaVersion, metadata.SchemaVersion), PackageID: packageID, File: entry, Field: "schema_version"})
		}
		if hasDiagnosticErrors(diagnostics) {
			continue
		}

		switch descriptor.Type {
		case "card_catalog":
			if loadedCardCatalog {
				diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "MULTIPLE_CARD_CATALOGS", Message: "Slice 005 supports one active card catalog", PackageID: packageID, File: entry})
				continue
			}
			if err := decodeStrict(content, &data.Cards); err != nil {
				diagnostics = append(diagnostics, packageSchemaDiagnostic(packageID, entry, err))
				continue
			}
			loadedCardCatalog = true
		case "operation_catalog":
			if loadedOperationCatalog {
				diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "MULTIPLE_OPERATION_CATALOGS", Message: "Slice 005 supports one active operation catalog", PackageID: packageID, File: entry})
				continue
			}
			if err := decodeStrict(content, &data.Operations); err != nil {
				diagnostics = append(diagnostics, packageSchemaDiagnostic(packageID, entry, err))
				continue
			}
			loadedOperationCatalog = true
		case "platform":
			var platform Platform
			if err := decodeStrict(content, &platform); err != nil {
				diagnostics = append(diagnostics, packageSchemaDiagnostic(packageID, entry, err))
				continue
			}
			if _, exists := data.Platforms[platform.ID]; exists {
				diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "DUPLICATE_PLATFORM", Message: fmt.Sprintf("duplicate platform content id %q", platform.ID), PackageID: packageID, File: entry})
				continue
			}
			data.Platforms[platform.ID] = platform
		case "adapter":
			var adapter Adapter
			if err := decodeStrict(content, &adapter); err != nil {
				diagnostics = append(diagnostics, packageSchemaDiagnostic(packageID, entry, err))
				continue
			}
			if _, exists := data.Adapters[adapter.ID]; exists {
				diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "DUPLICATE_ADAPTER", Message: fmt.Sprintf("duplicate adapter content id %q", adapter.ID), PackageID: packageID, File: entry})
				continue
			}
			data.Adapters[adapter.ID] = adapter
		case "run_profiles":
			if loadedRunProfiles {
				diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "MULTIPLE_RUN_PROFILE_CATALOGS", Message: "the current registry supports one active run-profile catalog", PackageID: packageID, File: entry})
				continue
			}
			if err := decodeStrict(content, &data.RunProfiles); err != nil {
				diagnostics = append(diagnostics, packageSchemaDiagnostic(packageID, entry, err))
				continue
			}
			loadedRunProfiles = true
		default:
			diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "PACKAGE_TYPE", Message: fmt.Sprintf("unsupported package type %q", descriptor.Type), PackageID: packageID, File: entry, Field: "type"})
			continue
		}
		data.PackageVersions[descriptor.ID] = descriptor.Version
		data.PackageEntryPath[descriptor.ID] = entry
		data.PackageContent[descriptor.ID] = string(content)
		data.PackageRecords = append(data.PackageRecords, PackageRecord{
			ID: descriptor.ID, Type: descriptor.Type, Version: descriptor.Version, SchemaVersion: descriptor.SchemaVersion,
			Status: descriptor.Status, Entry: descriptor.Entry, Hash: hashBytes(content), Dependencies: descriptor.Dependencies, ResolvedOrder: resolvedIndex + 1,
		})
	}
	if !loadedCardCatalog {
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "CARD_CATALOG_REQUIRED", Message: "one card catalog package is required"})
	}
	if !loadedOperationCatalog {
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "OPERATION_CATALOG_REQUIRED", Message: "one operation catalog package is required"})
	}
	if len(data.Platforms) == 0 {
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "PLATFORM_REQUIRED", Message: "at least one platform package is required"})
	}
	if len(data.Adapters) == 0 {
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "ADAPTER_REQUIRED", Message: "at least one adapter package is required"})
	}
	if !loadedRunProfiles {
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "RUN_PROFILES_REQUIRED", Message: "one run-profile package is required"})
	}
	if !hasDiagnosticErrors(diagnostics) {
		diagnostics = append(diagnostics, validate(data)...)
	}
	if hasDiagnosticErrors(diagnostics) {
		return nil, &LoadError{Diagnostics: diagnostics}
	}

	// Keep record order deterministic even if a future loader builds maps first.
	sort.SliceStable(data.PackageRecords, func(i, j int) bool {
		return data.PackageRecords[i].ResolvedOrder < data.PackageRecords[j].ResolvedOrder
	})
	var identityParts []string
	for _, record := range data.PackageRecords {
		identityParts = append(identityParts, record.ID+"@"+record.Version+":"+record.Hash)
	}
	data.ConfigurationHash = hashBytes([]byte(strings.Join(identityParts, "|")))
	data.Diagnostics = append([]Diagnostic(nil), diagnostics...)
	_ = registryIndex
	return data, nil
}

func validateRegistryHeader(registry Registry, file string) []Diagnostic {
	var diagnostics []Diagnostic
	if registry.SchemaVersion != "1.0" {
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "REGISTRY_SCHEMA_VERSION", Message: fmt.Sprintf("unsupported registry schema version %q; expected 1.0", registry.SchemaVersion), File: file, Field: "schema_version"})
	}
	if registry.EngineAPI != EngineAPI {
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "ENGINE_API", Message: fmt.Sprintf("registry requires engine API %q; this build supports %q", registry.EngineAPI, EngineAPI), File: file, Field: "engine_api"})
	}
	if len(registry.Packages) == 0 {
		diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "EMPTY_REGISTRY", Message: "registry contains no packages", File: file, Field: "packages"})
	}
	return diagnostics
}

func validateDescriptor(d PackageDescriptor, file string) []Diagnostic {
	var out []Diagnostic
	add := func(code, message, field string) {
		out = append(out, Diagnostic{Severity: "error", Code: code, Message: message, PackageID: d.ID, File: file, Field: field})
	}
	if strings.TrimSpace(d.ID) == "" {
		add("PACKAGE_ID_REQUIRED", "package id is required", "id")
	}
	if strings.TrimSpace(d.Type) == "" {
		add("PACKAGE_TYPE_REQUIRED", "package type is required", "type")
	}
	if strings.TrimSpace(d.Version) == "" {
		add("PACKAGE_VERSION_REQUIRED", "package version is required", "version")
	}
	if d.SchemaVersion != "1.0" {
		add("PACKAGE_SCHEMA_VERSION", fmt.Sprintf("unsupported package schema version %q; expected 1.0", d.SchemaVersion), "schema_version")
	}
	if d.Status != "approved" && d.Status != "draft" && d.Status != "deprecated" {
		add("PACKAGE_STATUS", fmt.Sprintf("unsupported package status %q", d.Status), "status")
	}
	if strings.TrimSpace(d.Entry) == "" || strings.HasPrefix(d.Entry, "/") || strings.Contains(d.Entry, "..") || !fs.ValidPath(d.Entry) {
		add("PACKAGE_ENTRY", fmt.Sprintf("package entry %q is not a safe relative path", d.Entry), "entry")
	}
	if d.Compatibility.EngineAPI != EngineAPI {
		add("PACKAGE_ENGINE_API", fmt.Sprintf("package requires engine API %q; expected %q", d.Compatibility.EngineAPI, EngineAPI), "compatibility.engine_api")
	}
	return out
}

func resolveOrder(list []PackageDescriptor, descriptors map[string]PackageDescriptor) ([]string, []Diagnostic) {
	state := map[string]int{}
	var order []string
	var diagnostics []Diagnostic
	var visit func(string, []string)
	visit = func(id string, stack []string) {
		if state[id] == 2 {
			return
		}
		if state[id] == 1 {
			cycle := append(stack, id)
			diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "DEPENDENCY_CYCLE", Message: "package dependency cycle: " + strings.Join(cycle, " -> "), PackageID: id, Field: "dependencies"})
			return
		}
		descriptor, exists := descriptors[id]
		if !exists {
			return
		}
		state[id] = 1
		for _, dep := range descriptor.Dependencies {
			depDescriptor, exists := descriptors[dep.ID]
			if !exists {
				diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "MISSING_DEPENDENCY", Message: fmt.Sprintf("package %s requires missing package %s@%s", id, dep.ID, dep.Version), PackageID: id, Field: "dependencies"})
				continue
			}
			if dep.Version != "" && depDescriptor.Version != dep.Version {
				diagnostics = append(diagnostics, Diagnostic{Severity: "error", Code: "DEPENDENCY_VERSION", Message: fmt.Sprintf("package %s requires %s@%s but registry provides %s", id, dep.ID, dep.Version, depDescriptor.Version), PackageID: id, Field: "dependencies"})
			}
			visit(dep.ID, append(stack, id))
		}
		state[id] = 2
		order = append(order, id)
	}
	for _, descriptor := range list {
		visit(descriptor.ID, nil)
	}
	return order, diagnostics
}

func packageSchemaDiagnostic(id, file string, err error) Diagnostic {
	return Diagnostic{Severity: "error", Code: "PACKAGE_SCHEMA", Message: fmt.Sprintf("package schema validation failed: %v", err), PackageID: id, File: file}
}
func loadErr(d Diagnostic) error { return &LoadError{Diagnostics: []Diagnostic{d}} }
func hasDiagnosticErrors(diags []Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == "error" {
			return true
		}
	}
	return false
}
func configurationSetHash(registryHash string, records []PackageRecord) string {
	var builder strings.Builder
	builder.WriteString(registryHash)
	for _, record := range records {
		builder.WriteString("|")
		builder.WriteString(record.ID)
		builder.WriteString("@")
		builder.WriteString(record.Version)
		builder.WriteString(":")
		builder.WriteString(record.Hash)
	}
	return hashBytes([]byte(builder.String()))
}

func hashBytes(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func readBytes(fsys fs.FS, filename string, overrides map[string][]byte) ([]byte, error) {
	if overrides != nil {
		if value, ok := overrides[filename]; ok {
			return value, nil
		}
	}
	return fs.ReadFile(fsys, filename)
}

func decodeStrict(content []byte, target interface{}) error {
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple JSON values")
		}
		return err
	}
	return nil
}
