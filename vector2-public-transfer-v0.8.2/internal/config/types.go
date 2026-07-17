package config

const EngineAPI = "vector-config/v1"

type Registry struct {
	SchemaVersion string              `json:"schema_version"`
	EngineAPI     string              `json:"engine_api"`
	Packages      []PackageDescriptor `json:"packages"`
}

type PackageDescriptor struct {
	ID            string               `json:"id"`
	Type          string               `json:"type"`
	Version       string               `json:"version"`
	SchemaVersion string               `json:"schema_version"`
	Status        string               `json:"status"`
	Entry         string               `json:"entry"`
	Dependencies  []PackageDependency  `json:"dependencies,omitempty"`
	Compatibility PackageCompatibility `json:"compatibility"`
}

type PackageDependency struct {
	ID      string `json:"id"`
	Version string `json:"version"`
}

type PackageCompatibility struct {
	EngineAPI string `json:"engine_api"`
}

type PackageRecord struct {
	ID            string              `json:"id"`
	Type          string              `json:"type"`
	Version       string              `json:"version"`
	SchemaVersion string              `json:"schema_version"`
	Status        string              `json:"status"`
	Entry         string              `json:"entry"`
	Hash          string              `json:"hash"`
	Dependencies  []PackageDependency `json:"dependencies,omitempty"`
	ResolvedOrder int                 `json:"resolved_order"`
}

type Diagnostic struct {
	Severity  string `json:"severity"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	PackageID string `json:"package_id,omitempty"`
	File      string `json:"file,omitempty"`
	ObjectID  string `json:"object_id,omitempty"`
	Field     string `json:"field,omitempty"`
}

type packageMetadata struct {
	ID            string `json:"id"`
	Version       string `json:"version"`
	SchemaVersion string `json:"schema_version"`
}

type CardCatalog struct {
	ID               string           `json:"id"`
	Version          string           `json:"version"`
	SchemaVersion    string           `json:"schema_version"`
	Cards            []CardDefinition `json:"cards"`
	StatusPrecedence []string         `json:"status_precedence"`
}

type CardDefinition struct {
	ID                 string   `json:"id"`
	Name               string   `json:"name"`
	AllowedOperations  []string `json:"allowed_operations"`
	RequiredRoles      []string `json:"required_roles"`
	Rollup             string   `json:"rollup"`
	AnnotationEmission string   `json:"annotation_emission"`
}

type OperationCatalog struct {
	ID            string                `json:"id"`
	Version       string                `json:"version"`
	SchemaVersion string                `json:"schema_version"`
	Operations    []OperationDefinition `json:"operations"`
}

type OperationDefinition struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	RequiredFields []string `json:"required_fields"`
	OptionalFields []string `json:"optional_fields"`
}

type Platform struct {
	ID            string            `json:"id"`
	Version       string            `json:"version"`
	SchemaVersion string            `json:"schema_version"`
	Name          string            `json:"name"`
	Layouts       map[string]Layout `json:"layouts"`
	Displays      []Display         `json:"displays"`
}

type Layout struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Controls []LayoutControl `json:"controls"`
}

type LayoutControl struct {
	ID    string `json:"id"`
	Edge  string `json:"edge"`
	Order int    `json:"order"`
}

type Display struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Layout   string   `json:"layout"`
	Maturity string   `json:"maturity,omitempty"`
	Screens  []Screen `json:"screens"`
}

type Screen struct {
	ID       string           `json:"id"`
	Name     string           `json:"name"`
	Title    string           `json:"title"`
	Maturity string           `json:"maturity,omitempty"`
	Controls []ControlBinding `json:"controls"`
	Elements []Element        `json:"elements"`
}

type ControlBinding struct {
	ID             string        `json:"id"`
	Label          string        `json:"label"`
	SemanticAction string        `json:"semantic_action"`
	Transition     string        `json:"transition"`
	Maturity       string        `json:"maturity,omitempty"`
	Effects        []StateEffect `json:"effects,omitempty"`
}

type StateEffect struct {
	DisplayID string `json:"display"`
	Screen    string `json:"screen"`
	Knowledge string `json:"knowledge,omitempty"`
}

type Element struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Value    string `json:"value"`
	Maturity string `json:"maturity,omitempty"`
}

type Adapter struct {
	ID                  string                          `json:"id"`
	Version             string                          `json:"version"`
	SchemaVersion       string                          `json:"schema_version"`
	Name                string                          `json:"name"`
	Capabilities        []string                        `json:"capabilities"`
	Document            DocumentDefinition              `json:"document"`
	CardWrapperMappings map[string]CardWrapperMapping   `json:"card_wrapper_mappings"`
	Constructs          map[string]ConstructDefinition  `json:"constructs"`
	OperationMappings   []OperationMapping              `json:"operation_mappings"`
	Results             ResultMapping                   `json:"results"`
	FakeExecution       FakeExecution                   `json:"fake_execution"`
	ExternalResults     map[string]ExternalResultFormat `json:"external_results,omitempty"`
	Import              ImportDefinition                `json:"import,omitempty"`
}

// ImportDefinition declares a bounded, configuration-driven legacy XML importer.
type ImportDefinition struct {
	Format        string               `json:"format,omitempty"`
	RootTag       string               `json:"root_tag,omitempty"`
	StepContainer string               `json:"step_container,omitempty"`
	Test          TestImportMapping    `json:"test,omitempty"`
	InitialStates []ImportInitialState `json:"initial_states,omitempty"`
	StepMappings  []StepImportMapping  `json:"step_mappings,omitempty"`
}

type TestImportMapping struct {
	IDPath       string `json:"id_path,omitempty"`
	NamePath     string `json:"name_path,omitempty"`
	PlatformPath string `json:"platform_path,omitempty"`
	DefaultID    string `json:"default_id,omitempty"`
	DefaultName  string `json:"default_name,omitempty"`
	Platform     string `json:"platform,omitempty"`
}

type ImportInitialState struct {
	DisplayID string `json:"display"`
	Screen    string `json:"screen"`
	Knowledge string `json:"knowledge"`
}

type StepImportMapping struct {
	Tag        string                 `json:"tag"`
	CardType   string                 `json:"card_type"`
	Name       string                 `json:"name"`
	IDPath     string                 `json:"id_path,omitempty"`
	Composite  bool                   `json:"composite,omitempty"`
	Operations []ImportedOperationMap `json:"operations"`
}

type ImportedOperationMap struct {
	NodePath string               `json:"node_path,omitempty"`
	Kind     string               `json:"kind"`
	Role     string               `json:"role"`
	Fields   []ImportFieldMapping `json:"fields"`
}

type ImportFieldMapping struct {
	Target  string `json:"target"`
	Path    string `json:"path"`
	Default string `json:"default,omitempty"`
}

type CardWrapperMapping struct {
	ConstructType string            `json:"construct_type"`
	Fields        []FieldMapping    `json:"fields"`
	SlotByRole    map[string]string `json:"slot_by_role,omitempty"`
	DefaultSlot   string            `json:"default_slot,omitempty"`
}

type DocumentDefinition struct {
	RootTag    string         `json:"root_tag"`
	FieldOrder []string       `json:"field_order,omitempty"`
	Fields     []FieldMapping `json:"fields,omitempty"`
}

type ConstructDefinition struct {
	Tag          string   `json:"tag"`
	FieldOrder   []string `json:"field_order"`
	ContentOrder []string `json:"content_order,omitempty"`
}

type OperationMapping struct {
	OperationKind        string         `json:"operation_kind"`
	ConstructType        string         `json:"construct_type"`
	Fields               []FieldMapping `json:"fields"`
	WrapperConstructType string         `json:"wrapper_construct_type,omitempty"`
	WrapperFields        []FieldMapping `json:"wrapper_fields,omitempty"`
	ChildSlot            string         `json:"child_slot,omitempty"`
}

type FieldMapping struct {
	Target  string `json:"target"`
	Source  string `json:"source"`
	Default string `json:"default"`
}

type FakeExecution struct {
	DefaultStatus         string                  `json:"default_status"`
	DefaultMessage        string                  `json:"default_message"`
	DurationByKind        map[string]int          `json:"duration_by_kind"`
	AssertionSequence     []FakeAssertionEvidence `json:"assertion_sequence"`
	AssertionStopStatuses []string                `json:"assertion_stop_statuses"`
	BlockedAssertion      FakeAssertionEvidence   `json:"blocked_assertion"`
	Scenarios             map[string]FakeScenario `json:"scenarios,omitempty"`
}

type FakeScenario struct {
	DefaultStatus         string                  `json:"default_status"`
	DefaultMessage        string                  `json:"default_message"`
	DurationByKind        map[string]int          `json:"duration_by_kind"`
	AssertionSequence     []FakeAssertionEvidence `json:"assertion_sequence"`
	AssertionStopStatuses []string                `json:"assertion_stop_statuses"`
	BlockedAssertion      FakeAssertionEvidence   `json:"blocked_assertion"`
}

type FakeAssertionEvidence struct {
	Status     string `json:"status"`
	Message    string `json:"message"`
	DurationMS int    `json:"duration_ms"`
}

type ResultMapping struct {
	Collection    string            `json:"collection"`
	IDField       string            `json:"id_field"`
	StatusField   string            `json:"status_field"`
	DurationField string            `json:"duration_field"`
	MessageField  string            `json:"message_field"`
	StatusMap     map[string]string `json:"status_map"`
}

// RunProfileCatalog contains executable and external-result discovery profiles.
type RunProfileCatalog struct {
	ID                string                   `json:"id"`
	Version           string                   `json:"version"`
	SchemaVersion     string                   `json:"schema_version"`
	RunProfiles       []RunProfile             `json:"run_profiles"`
	DiscoveryProfiles []ResultDiscoveryProfile `json:"discovery_profiles"`
}

type RunProfile struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	AdapterID        string            `json:"adapter_id"`
	Executor         string            `json:"executor"`
	Fixture          string            `json:"fixture,omitempty"`
	TimeoutMS        int               `json:"timeout_ms"`
	ArtifactFilename string            `json:"artifact_filename"`
	Environment      map[string]string `json:"environment,omitempty"`
	Description      string            `json:"description,omitempty"`
}

type ResultDiscoveryProfile struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	AdapterID    string   `json:"adapter_id"`
	Roots        []string `json:"roots"`
	Patterns     []string `json:"patterns"`
	Recursive    bool     `json:"recursive"`
	ResultFormat string   `json:"result_format"`
	Description  string   `json:"description,omitempty"`
}

type ExternalResultFormat struct {
	Format         string            `json:"format"`
	RootTag        string            `json:"root_tag,omitempty"`
	SummaryFields  map[string]string `json:"summary_fields"`
	StepCollection string            `json:"step_collection"`
	StepFields     map[string]string `json:"step_fields"`
	StatusMap      map[string]string `json:"status_map"`
}

type RegistryData struct {
	Registry          Registry
	Cards             CardCatalog
	Operations        OperationCatalog
	Platforms         map[string]Platform
	Adapters          map[string]Adapter
	RunProfiles       RunProfileCatalog
	PackageVersions   map[string]string
	PackageEntryPath  map[string]string
	PackageRecords    []PackageRecord
	PackageContent    map[string]string
	RegistryHash      string
	ConfigurationHash string
	ResolutionOrder   []string
	Diagnostics       []Diagnostic
}

func (p Platform) FindDisplay(id string) *Display {
	for i := range p.Displays {
		if p.Displays[i].ID == id {
			return &p.Displays[i]
		}
	}
	return nil
}
func (d Display) FindScreen(id string) *Screen {
	for i := range d.Screens {
		if d.Screens[i].ID == id {
			return &d.Screens[i]
		}
	}
	return nil
}
func (s Screen) FindControl(id string) *ControlBinding {
	for i := range s.Controls {
		if s.Controls[i].ID == id {
			return &s.Controls[i]
		}
	}
	return nil
}
func (s Screen) FindElement(id string) *Element {
	for i := range s.Elements {
		if s.Elements[i].ID == id {
			return &s.Elements[i]
		}
	}
	return nil
}
func (a Adapter) FindOperationMapping(kind string) *OperationMapping {
	for i := range a.OperationMappings {
		if a.OperationMappings[i].OperationKind == kind {
			return &a.OperationMappings[i]
		}
	}
	return nil
}
func (c CardCatalog) FindCard(id string) *CardDefinition {
	for i := range c.Cards {
		if c.Cards[i].ID == id {
			return &c.Cards[i]
		}
	}
	return nil
}
func (o OperationCatalog) FindOperation(id string) *OperationDefinition {
	for i := range o.Operations {
		if o.Operations[i].ID == id {
			return &o.Operations[i]
		}
	}
	return nil
}
func (r *RegistryData) FindPackage(id string) *PackageRecord {
	for i := range r.PackageRecords {
		if r.PackageRecords[i].ID == id {
			return &r.PackageRecords[i]
		}
	}
	return nil
}

func (r RunProfileCatalog) FindRunProfile(id string) *RunProfile {
	for i := range r.RunProfiles {
		if r.RunProfiles[i].ID == id {
			return &r.RunProfiles[i]
		}
	}
	return nil
}
func (r RunProfileCatalog) FindDiscoveryProfile(id string) *ResultDiscoveryProfile {
	for i := range r.DiscoveryProfiles {
		if r.DiscoveryProfiles[i].ID == id {
			return &r.DiscoveryProfiles[i]
		}
	}
	return nil
}
