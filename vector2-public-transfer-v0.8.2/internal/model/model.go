package model

// Diagnostic describes a syntax, semantic, platform, adapter, or run finding.
type Diagnostic struct {
	Stage    string `json:"stage"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	EntityID string `json:"entity_id,omitempty"`
	Line     int    `json:"line,omitempty"`
}

// SourceRange is a 1-based inclusive line range in the canonical document.
type SourceRange struct {
	StartLine int `json:"start_line"`
	EndLine   int `json:"end_line"`
}

// FieldSource tracks the raw source location for a semantic field.
type FieldSource struct {
	EntityID string      `json:"entity_id"`
	Field    string      `json:"field"`
	Range    SourceRange `json:"range"`
}

// StateDeclaration establishes initial platform state.
type StateDeclaration struct {
	DisplayID string `json:"display_id"`
	Screen    string `json:"screen"`
	Knowledge string `json:"knowledge"`
}

// Annotation is a semantic note with explicit attachment.
type Annotation struct {
	ID      string            `json:"id"`
	Scope   string            `json:"scope"`
	Target  string            `json:"target"`
	Content string            `json:"content"`
	Fields  map[string]string `json:"fields"`
	Range   SourceRange       `json:"range"`
}

// Operation is one ordered semantic operation inside a card.
type Operation struct {
	ID     string            `json:"id"`
	Kind   string            `json:"kind"`
	Role   string            `json:"role"`
	Fields map[string]string `json:"fields"`
	Range  SourceRange       `json:"range"`
}

// Card is the smallest independently meaningful authoring/result unit.
type Card struct {
	ID            string             `json:"id"`
	Type          string             `json:"type"`
	Name          string             `json:"name"`
	Fields        map[string]string  `json:"fields"`
	InitialStates []StateDeclaration `json:"initial_states,omitempty"`
	Operations    []Operation        `json:"operations,omitempty"`
	Annotations   []Annotation       `json:"annotations,omitempty"`
	Range         SourceRange        `json:"range"`
}

// TestDocument is the parsed semantic representation of one Vector intent document.
type TestDocument struct {
	IntentVersion string        `json:"intent_version"`
	Cards         []Card        `json:"cards"`
	Diagnostics   []Diagnostic  `json:"diagnostics,omitempty"`
	FieldSources  []FieldSource `json:"-"`
}

func (d *TestDocument) TestDefinition() *Card {
	for i := range d.Cards {
		if d.Cards[i].Type == "test_definition" {
			return &d.Cards[i]
		}
	}
	return nil
}

func (d *TestDocument) FindCard(id string) *Card {
	for i := range d.Cards {
		if d.Cards[i].ID == id {
			return &d.Cards[i]
		}
	}
	return nil
}

func (d *TestDocument) FindOperation(id string) (*Card, *Operation) {
	for i := range d.Cards {
		for j := range d.Cards[i].Operations {
			if d.Cards[i].Operations[j].ID == id {
				return &d.Cards[i], &d.Cards[i].Operations[j]
			}
		}
	}
	return nil, nil
}

func (d *TestDocument) FindAnnotation(id string) (*Card, *Annotation) {
	for i := range d.Cards {
		for j := range d.Cards[i].Annotations {
			if d.Cards[i].Annotations[j].ID == id {
				return &d.Cards[i], &d.Cards[i].Annotations[j]
			}
		}
	}
	return nil, nil
}

// StateValue explicitly separates value from knowledge status.
type StateValue struct {
	Value     string `json:"value"`
	Knowledge string `json:"knowledge"`
	Source    string `json:"source"`
}

// PlatformState contains bounded display state.
type PlatformState struct {
	Displays map[string]StateValue `json:"displays"`
}

// CardState records state before and after one card.
type CardState struct {
	CardID       string        `json:"card_id"`
	DefinitionID string        `json:"definition_id,omitempty"`
	CallCardID   string        `json:"call_card_id,omitempty"`
	InvocationID string        `json:"invocation_id,omitempty"`
	Before       PlatformState `json:"before"`
	After        PlatformState `json:"after"`
	Diagnostics  []Diagnostic  `json:"diagnostics,omitempty"`
}

// BoundOperation is an adapter-neutral operation after platform resolution.
type BoundOperation struct {
	CardID                string            `json:"card_id"`
	DefinitionCardID      string            `json:"definition_card_id,omitempty"`
	DefinitionOperationID string            `json:"definition_operation_id,omitempty"`
	CallCardID            string            `json:"call_card_id,omitempty"`
	InvocationID          string            `json:"invocation_id,omitempty"`
	ID                    string            `json:"id"`
	Kind                  string            `json:"kind"`
	Role                  string            `json:"role"`
	Fields                map[string]string `json:"fields"`
	Binding               map[string]string `json:"binding,omitempty"`
	SourceType            string            `json:"source_type"`
	SourceRange           SourceRange       `json:"source_range"`
}

// FieldProvenance explains how a generated field was produced.
type FieldProvenance struct {
	GeneratedID  string      `json:"generated_id"`
	CallCardID   string      `json:"call_card_id,omitempty"`
	InvocationID string      `json:"invocation_id,omitempty"`
	TargetField  string      `json:"target_field"`
	Value        string      `json:"value"`
	SourceKind   string      `json:"source_kind"`
	SourcePath   string      `json:"source_path"`
	CardID       string      `json:"card_id"`
	OperationID  string      `json:"operation_id"`
	SourceRange  SourceRange `json:"source_range"`
	TargetRange  SourceRange `json:"target_range"`
}

// GeneratedField is one ordered target field.
type GeneratedField struct {
	Name       string          `json:"name"`
	Value      string          `json:"value"`
	Provenance FieldProvenance `json:"provenance"`
}

// GeneratedSlot is one named insertion point in a structured target construct.
type GeneratedSlot struct {
	Name     string               `json:"name"`
	Children []GeneratedConstruct `json:"children"`
}

// GeneratedConstruct is a structured target construct before rendering.
type GeneratedConstruct struct {
	ID           string               `json:"id"`
	CallCardID   string               `json:"call_card_id,omitempty"`
	InvocationID string               `json:"invocation_id,omitempty"`
	Type         string               `json:"type"`
	Tag          string               `json:"tag"`
	CardID       string               `json:"card_id"`
	OperationID  string               `json:"operation_id,omitempty"`
	Fields       []GeneratedField     `json:"fields,omitempty"`
	Children     []GeneratedConstruct `json:"children,omitempty"`
	Slots        []GeneratedSlot      `json:"slots,omitempty"`
	TargetRange  SourceRange          `json:"target_range"`
}

// TraceRecord is the authoritative semantic-to-target bridge.
type TraceRecord struct {
	CardID          string      `json:"card_id"`
	CallCardID      string      `json:"call_card_id,omitempty"`
	InvocationID    string      `json:"invocation_id,omitempty"`
	OperationID     string      `json:"operation_id"`
	GeneratedID     string      `json:"generated_id"`
	GeneratedType   string      `json:"generated_type"`
	ParentGenerated string      `json:"parent_generated,omitempty"`
	TraceRole       string      `json:"trace_role,omitempty"`
	SourceRange     SourceRange `json:"source_range"`
	TargetRange     SourceRange `json:"target_range"`
}

// PackageSnapshot pins one configuration package used for compilation.
type PackageSnapshot struct {
	ID            string `json:"id"`
	Type          string `json:"type"`
	Version       string `json:"version"`
	SchemaVersion string `json:"schema_version"`
	Hash          string `json:"hash"`
}

// CardCompilationView exposes card-local and effective fragments from the same compiler.
type CardCompilationView struct {
	CardID       string               `json:"card_id"`
	LocalXML     string               `json:"local_xml"`
	EffectiveXML string               `json:"effective_xml"`
	Constructs   []GeneratedConstruct `json:"constructs"`
	Trace        []TraceRecord        `json:"trace"`
	Provenance   []FieldProvenance    `json:"provenance"`
}

// Compilation is the full adapter compilation result.
type Compilation struct {
	AdapterID         string                         `json:"adapter_id"`
	AdapterVer        string                         `json:"adapter_version"`
	Constructs        []GeneratedConstruct           `json:"constructs"`
	XML               string                         `json:"xml"`
	Trace             []TraceRecord                  `json:"trace"`
	Provenance        []FieldProvenance              `json:"provenance"`
	Diagnostics       []Diagnostic                   `json:"diagnostics,omitempty"`
	SemanticOps       []BoundOperation               `json:"semantic_operations"`
	DocumentFields    []GeneratedField               `json:"document_fields,omitempty"`
	CardViews         map[string]CardCompilationView `json:"card_views,omitempty"`
	ArtifactHash      string                         `json:"artifact_hash"`
	RegistryHash      string                         `json:"registry_hash"`
	ConfigurationHash string                         `json:"configuration_hash"`
	Packages          []PackageSnapshot              `json:"packages"`
}

// PhysicalResult is normalized tool evidence for one target construct.
type PhysicalResult struct {
	GeneratedID string `json:"generated_id"`
	RawStatus   string `json:"raw_status"`
	Status      string `json:"status"`
	DurationMS  int    `json:"duration_ms"`
	Message     string `json:"message,omitempty"`
}

// OperationResult maps physical evidence to a semantic operation.
type OperationResult struct {
	CardID       string           `json:"card_id"`
	CallCardID   string           `json:"call_card_id,omitempty"`
	InvocationID string           `json:"invocation_id,omitempty"`
	OperationID  string           `json:"operation_id"`
	Kind         string           `json:"kind"`
	Status       string           `json:"status"`
	Physical     []PhysicalResult `json:"physical"`
	Expected     string           `json:"expected,omitempty"`
	Actual       string           `json:"actual,omitempty"`
	ActualSource string           `json:"actual_source,omitempty"`
}

// CardResult rolls operation results into one meaningful result.
type CardResult struct {
	CardID       string            `json:"card_id"`
	DefinitionID string            `json:"definition_id,omitempty"`
	CallCardID   string            `json:"call_card_id,omitempty"`
	InvocationID string            `json:"invocation_id,omitempty"`
	CardName     string            `json:"card_name"`
	Status       string            `json:"status"`
	Operations   []OperationResult `json:"operations"`
}

// ProcedureContract declares conservative entry and exit state guarantees.
type ProcedureContract struct {
	Requires  map[string]StateValue `json:"requires,omitempty"`
	Ensures   map[string]StateValue `json:"ensures,omitempty"`
	Preserves []string              `json:"preserves,omitempty"`
	MayChange []string              `json:"may_change,omitempty"`
}

// ProcedureDefinition is an independently persisted reusable intent document.
type ProcedureDefinition struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Revision string            `json:"revision"`
	Platform string            `json:"platform"`
	Path     string            `json:"path"`
	Hash     string            `json:"hash"`
	Contract ProcedureContract `json:"contract"`
	Document *TestDocument     `json:"document"`
}

// ProcedureInvocation identifies one Call Card execution context.
type ProcedureInvocation struct {
	CallCardID   string        `json:"call_card_id"`
	InvocationID string        `json:"invocation_id"`
	ProcedureID  string        `json:"procedure_id"`
	Revision     string        `json:"revision"`
	CardIDs      []string      `json:"card_ids"`
	Before       PlatformState `json:"before"`
	After        PlatformState `json:"after"`
}

// CallResult retains invocation-specific child card results.
type CallResult struct {
	CallCardID   string       `json:"call_card_id"`
	InvocationID string       `json:"invocation_id"`
	ProcedureID  string       `json:"procedure_id"`
	Revision     string       `json:"revision"`
	Status       string       `json:"status"`
	Cards        []CardResult `json:"cards"`
}

// RunProfileSnapshot pins the exact execution profile used for a run.
type RunProfileSnapshot struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	AdapterID        string            `json:"adapter_id"`
	Executor         string            `json:"executor"`
	Fixture          string            `json:"fixture,omitempty"`
	TimeoutMS        int               `json:"timeout_ms"`
	ArtifactFilename string            `json:"artifact_filename"`
	Environment      map[string]string `json:"environment,omitempty"`
	PackageHash      string            `json:"package_hash"`
}

// RunRecord is the immutable operational record for one Vector-owned execution.
type RunRecord struct {
	RunID             string             `json:"run_id"`
	SourceType        string             `json:"source_type"`
	Profile           RunProfileSnapshot `json:"profile"`
	StartedAt         string             `json:"started_at"`
	CompletedAt       string             `json:"completed_at"`
	DurationMS        int                `json:"duration_ms"`
	ExecutionStatus   string             `json:"execution_status"`
	CompilationHash   string             `json:"compilation_hash"`
	ArtifactHash      string             `json:"artifact_hash"`
	ConfigurationHash string             `json:"configuration_hash"`
	GeneratedArtifact string             `json:"generated_artifact"`
	RawEvidencePath   string             `json:"raw_evidence_path"`
	NormalizedPath    string             `json:"normalized_path"`
	NormalizationID   string             `json:"normalization_id"`
}

// ReplayEvent is a truthful semantic reconstruction backed by authored intent and executor evidence.
type ReplayEvent struct {
	Sequence     int    `json:"sequence"`
	CallCardID   string `json:"call_card_id,omitempty"`
	InvocationID string `json:"invocation_id,omitempty"`
	CardID       string `json:"card_id"`
	OperationID  string `json:"operation_id"`
	Kind         string `json:"kind"`
	Label        string `json:"label"`
	Intended     string `json:"intended,omitempty"`
	Reported     string `json:"reported,omitempty"`
	Status       string `json:"status"`
	Expected     string `json:"expected,omitempty"`
	Actual       string `json:"actual,omitempty"`
	ActualSource string `json:"actual_source,omitempty"`
	DurationMS   int    `json:"duration_ms"`
}

// RunResult contains immutable raw evidence and derived normalized results.
type RunResult struct {
	RunID           string           `json:"run_id"`
	Run             RunRecord        `json:"run"`
	RawEvidence     string           `json:"raw_evidence"`
	RawEvidenceHash string           `json:"raw_evidence_hash"`
	Physical        []PhysicalResult `json:"physical"`
	Cards           []CardResult     `json:"cards"`
	Calls           []CallResult     `json:"calls,omitempty"`
	Replay          []ReplayEvent    `json:"replay"`
	ExecutedAt      string           `json:"executed_at"`
	ArtifactHash    string           `json:"artifact_hash"`
	OverallStatus   string           `json:"overall_status"`
}

// MigrationSourceRecord pins one immutable imported legacy source artifact.
type MigrationSourceRecord struct {
	ID              string `json:"id"`
	Filename        string `json:"filename"`
	OriginalPath    string `json:"original_path"`
	SnapshotPath    string `json:"snapshot_path"`
	Hash            string `json:"hash"`
	AdapterID       string `json:"adapter_id"`
	AdapterVersion  string `json:"adapter_version"`
	ImporterVersion string `json:"importer_version"`
	ImportedAt      string `json:"imported_at"`
}

// ImportedStepRecord preserves physical identity, source data, and recovery evidence.
type ImportedStepRecord struct {
	RecordID            string            `json:"record_id"`
	CardID              string            `json:"card_id"`
	PhysicalID          string            `json:"physical_id"`
	Tag                 string            `json:"tag"`
	Order               int               `json:"order"`
	Composite           bool              `json:"composite"`
	RawFragment         string            `json:"raw_fragment"`
	AllFields           map[string]string `json:"all_fields"`
	MappedPaths         []string          `json:"mapped_paths"`
	UnmappedFields      map[string]string `json:"unmapped_fields"`
	RecoveredOperations []string          `json:"recovered_operations"`
	Diagnostics         []Diagnostic      `json:"diagnostics,omitempty"`
}

// PromotionRecord preserves the human-confirmed bridge from imported cards to native intent.
type PromotionRecord struct {
	ID               string            `json:"id"`
	PromotedAt       string            `json:"promoted_at"`
	PromotedCardID   string            `json:"promoted_card_id"`
	SourceCardIDs    []string          `json:"source_card_ids"`
	OperationSources map[string]string `json:"operation_sources"`
	OriginalXML      string            `json:"original_xml"`
	RegeneratedXML   string            `json:"regenerated_xml,omitempty"`
	Status           string            `json:"status"`
}

// MigrationRecord is the durable import and promotion record for one legacy source.
type MigrationRecord struct {
	ID                  string                `json:"id"`
	Source              MigrationSourceRecord `json:"source"`
	Steps               []ImportedStepRecord  `json:"steps"`
	Promotions          []PromotionRecord     `json:"promotions,omitempty"`
	OriginalIntentPath  string                `json:"original_intent_path"`
	ImportedIntentPath  string                `json:"imported_intent_path"`
	PhysicalFidelityPct int                   `json:"physical_fidelity_pct"`
	MappedSteps         int                   `json:"mapped_steps"`
	TotalSteps          int                   `json:"total_steps"`
	CompositeSteps      int                   `json:"composite_steps"`
	UnmappedFieldCount  int                   `json:"unmapped_field_count"`
}

// CandidateOperation is a human-reviewable proposed native operation.
type CandidateOperation struct {
	ID          string            `json:"id"`
	Kind        string            `json:"kind"`
	Role        string            `json:"role"`
	Fields      map[string]string `json:"fields"`
	DerivedFrom string            `json:"derived_from"`
}

// MigrationCandidate is advisory until explicitly promoted by a human.
type MigrationCandidate struct {
	ID            string               `json:"id"`
	Name          string               `json:"name"`
	CardType      string               `json:"card_type"`
	SourceCardIDs []string             `json:"source_card_ids"`
	Operations    []CandidateOperation `json:"operations"`
	OriginalXML   string               `json:"original_xml"`
	Diagnostics   []Diagnostic         `json:"diagnostics,omitempty"`
	Confidence    string               `json:"confidence"`
}

// MigrationComparison shows historical physical source beside regenerated target output.
type MigrationComparison struct {
	PromotionID    string `json:"promotion_id"`
	PromotedCardID string `json:"promoted_card_id"`
	OriginalXML    string `json:"original_xml"`
	RegeneratedXML string `json:"regenerated_xml"`
	SemanticStatus string `json:"semantic_status"`
}

// MigrationWorkspaceView is the migration-specific projection exposed to the UI.
type MigrationWorkspaceView struct {
	Active           bool                  `json:"active"`
	Record           *MigrationRecord      `json:"record,omitempty"`
	Candidate        *MigrationCandidate   `json:"candidate,omitempty"`
	Comparisons      []MigrationComparison `json:"comparisons,omitempty"`
	CanUndoPromotion bool                  `json:"can_undo_promotion"`
	ActiveAdapterID  string                `json:"active_adapter_id,omitempty"`
}

// ExternalArtifactReport is a physical-only report for a discovered result artifact.
type ExternalArtifactReport struct {
	ReportID               string           `json:"report_id"`
	SourceType             string           `json:"source_type"`
	ReportLevel            string           `json:"report_level"`
	SemanticTraceAvailable bool             `json:"semantic_trace_available"`
	DiscoveryProfileID     string           `json:"discovery_profile_id"`
	AdapterID              string           `json:"adapter_id"`
	ResultFormat           string           `json:"result_format"`
	Path                   string           `json:"path"`
	Filename               string           `json:"filename"`
	Hash                   string           `json:"hash"`
	ModifiedAt             string           `json:"modified_at"`
	DiscoveredAt           string           `json:"discovered_at"`
	ExternalRunID          string           `json:"external_run_id"`
	TestName               string           `json:"test_name"`
	RawStatus              string           `json:"raw_status"`
	Status                 string           `json:"status"`
	StartedAt              string           `json:"started_at"`
	DurationMS             int              `json:"duration_ms"`
	Message                string           `json:"message,omitempty"`
	Physical               []PhysicalResult `json:"physical"`
	RawEvidence            string           `json:"raw_evidence"`
	Diagnostics            []Diagnostic     `json:"diagnostics,omitempty"`
}
