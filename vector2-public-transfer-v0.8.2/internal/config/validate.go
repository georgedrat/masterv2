package config

import (
	"fmt"
	"strings"
)

var allowedMaturity = map[string]bool{"": true, "draft": true, "partial": true, "reviewed": true, "approved": true, "deprecated": true}
var allowedEffectKnowledge = map[string]bool{"": true, "known": true, "assumed": true, "verified": true, "expected": true, "inferred": true, "unknown": true, "ambiguous": true, "conflicting": true}

func validate(data *RegistryData) []Diagnostic {
	var diagnostics []Diagnostic
	add := func(severity, code, message, packageID, objectID, field string) {
		diagnostics = append(diagnostics, Diagnostic{Severity: severity, Code: code, Message: message, PackageID: packageID, ObjectID: objectID, Field: field, File: data.PackageEntryPath[packageID]})
	}
	for _, card := range data.Cards.Cards {
		for _, operationID := range card.AllowedOperations {
			if data.Operations.FindOperation(operationID) == nil {
				add("error", "UNKNOWN_OPERATION_REFERENCE", fmt.Sprintf("card %s references unknown operation %s", card.ID, operationID), data.Cards.ID, card.ID, "allowed_operations")
			}
		}
	}
	for _, platform := range data.Platforms {
		displayIDs := map[string]bool{}
		for _, display := range platform.Displays {
			if displayIDs[display.ID] {
				add("error", "DUPLICATE_DISPLAY", fmt.Sprintf("platform %s contains duplicate display %s", platform.ID, display.ID), platform.ID, display.ID, "displays")
			}
			displayIDs[display.ID] = true
			if !allowedMaturity[strings.ToLower(display.Maturity)] {
				add("error", "DISPLAY_MATURITY", fmt.Sprintf("display %s uses unsupported maturity %q", display.ID, display.Maturity), platform.ID, display.ID, "maturity")
			}
		}
		for _, display := range platform.Displays {
			layout, exists := platform.Layouts[display.Layout]
			if !exists {
				add("error", "UNKNOWN_LAYOUT", fmt.Sprintf("platform %s display %s references unknown layout %s", platform.ID, display.ID, display.Layout), platform.ID, display.ID, "layout")
				continue
			}
			layoutControls := map[string]bool{}
			for _, control := range layout.Controls {
				if layoutControls[control.ID] {
					add("error", "DUPLICATE_CONTROL", fmt.Sprintf("platform %s layout %s contains duplicate control %s", platform.ID, layout.ID, control.ID), platform.ID, layout.ID, "controls")
				}
				layoutControls[control.ID] = true
			}
			screenIDs := map[string]bool{}
			for _, screen := range display.Screens {
				if screenIDs[screen.ID] {
					add("error", "DUPLICATE_SCREEN", fmt.Sprintf("platform %s display %s contains duplicate screen %s", platform.ID, display.ID, screen.ID), platform.ID, display.ID, "screens")
				}
				screenIDs[screen.ID] = true
				if !allowedMaturity[strings.ToLower(screen.Maturity)] {
					add("error", "SCREEN_MATURITY", fmt.Sprintf("screen %s uses unsupported maturity %q", screen.ID, screen.Maturity), platform.ID, screen.ID, "maturity")
				}
			}
			for _, screen := range display.Screens {
				controlIDs := map[string]bool{}
				for _, control := range screen.Controls {
					if controlIDs[control.ID] {
						add("error", "DUPLICATE_SCREEN_CONTROL", fmt.Sprintf("screen %s contains duplicate control %s", screen.ID, control.ID), platform.ID, screen.ID, "controls")
					}
					controlIDs[control.ID] = true
					if !layoutControls[control.ID] {
						add("error", "CONTROL_NOT_IN_LAYOUT", fmt.Sprintf("screen %s uses control %s not present in layout %s", screen.ID, control.ID, layout.ID), platform.ID, screen.ID, "controls")
					}
					if !allowedMaturity[strings.ToLower(control.Maturity)] {
						add("error", "CONTROL_MATURITY", fmt.Sprintf("screen %s control %s uses unsupported maturity %q", screen.ID, control.ID, control.Maturity), platform.ID, screen.ID, "controls.maturity")
					}
					if control.Transition != "" && !screenIDs[control.Transition] {
						add("error", "UNKNOWN_TRANSITION", fmt.Sprintf("screen %s control %s transitions to unknown screen %s", screen.ID, control.ID, control.Transition), platform.ID, screen.ID, "controls.transition")
					}
					if control.Transition == "" && normalizedMaturity(control.Maturity) == "approved" {
						add("error", "APPROVED_TRANSITION_REQUIRED", fmt.Sprintf("approved control %s on screen %s must define a transition", control.ID, screen.ID), platform.ID, screen.ID, "controls.transition")
					}
					for _, effect := range control.Effects {
						target := platform.FindDisplay(effect.DisplayID)
						if target == nil {
							add("error", "UNKNOWN_EFFECT_DISPLAY", fmt.Sprintf("screen %s control %s effect references unknown display %s", screen.ID, control.ID, effect.DisplayID), platform.ID, screen.ID, "controls.effects.display")
							continue
						}
						if !allowedEffectKnowledge[strings.ToLower(effect.Knowledge)] {
							add("error", "EFFECT_KNOWLEDGE", fmt.Sprintf("screen %s control %s effect uses unsupported knowledge %q", screen.ID, control.ID, effect.Knowledge), platform.ID, screen.ID, "controls.effects.knowledge")
						}
						if effect.Screen != "" && effect.Screen != "unknown" && target.FindScreen(effect.Screen) == nil {
							add("error", "UNKNOWN_EFFECT_SCREEN", fmt.Sprintf("screen %s control %s effect points %s to unknown screen %s", screen.ID, control.ID, effect.DisplayID, effect.Screen), platform.ID, screen.ID, "controls.effects.screen")
						}
					}
				}
				elementIDs := map[string]bool{}
				for _, element := range screen.Elements {
					if elementIDs[element.ID] {
						add("error", "DUPLICATE_ELEMENT", fmt.Sprintf("screen %s contains duplicate element %s", screen.ID, element.ID), platform.ID, screen.ID, "elements")
					}
					elementIDs[element.ID] = true
					if !allowedMaturity[strings.ToLower(element.Maturity)] {
						add("error", "ELEMENT_MATURITY", fmt.Sprintf("screen %s element %s uses unsupported maturity %q", screen.ID, element.ID, element.Maturity), platform.ID, screen.ID, "elements.maturity")
					}
				}
				if normalizedMaturity(screen.Maturity) == "partial" {
					add("warning", "PARTIAL_SCREEN", fmt.Sprintf("screen %s is intentionally partial", screen.ID), platform.ID, screen.ID, "maturity")
				}
			}
		}
	}
	for _, adapter := range data.Adapters {
		if adapter.Document.RootTag == "" {
			add("error", "ROOT_TAG_REQUIRED", fmt.Sprintf("adapter %s has no document root tag", adapter.ID), adapter.ID, adapter.ID, "document.root_tag")
		}
		documentOrder := map[string]bool{}
		for _, field := range adapter.Document.FieldOrder {
			documentOrder[field] = true
		}
		for _, mapping := range adapter.Document.Fields {
			if !documentOrder[mapping.Target] {
				add("error", "DOCUMENT_FIELD_ORDER_MISSING", fmt.Sprintf("document mapping target %s is absent from document field order", mapping.Target), adapter.ID, adapter.ID, "document.fields.target")
			}
		}
		for constructID, construct := range adapter.Constructs {
			ordered := map[string]bool{}
			for _, field := range construct.FieldOrder {
				ordered[field] = true
			}
			for _, token := range construct.ContentOrder {
				parts := strings.SplitN(token, ":", 2)
				if len(parts) != 2 || (parts[0] != "field" && parts[0] != "slot") || strings.TrimSpace(parts[1]) == "" {
					add("error", "CONTENT_ORDER_TOKEN", fmt.Sprintf("construct %s has invalid content-order token %q", constructID, token), adapter.ID, constructID, "content_order")
					continue
				}
				if parts[0] == "field" && !ordered[parts[1]] {
					add("error", "CONTENT_ORDER_FIELD", fmt.Sprintf("construct %s content order references unknown field %s", constructID, parts[1]), adapter.ID, constructID, "content_order")
				}
			}
		}
		for cardType, wrapper := range adapter.CardWrapperMappings {
			if data.Cards.FindCard(cardType) == nil {
				add("error", "UNKNOWN_CARD_MAPPING", fmt.Sprintf("adapter %s has wrapper for unknown card type %s", adapter.ID, cardType), adapter.ID, cardType, "card_wrapper_mappings")
			}
			construct, exists := adapter.Constructs[wrapper.ConstructType]
			if !exists {
				add("error", "UNKNOWN_CONSTRUCT", fmt.Sprintf("adapter %s wrapper references unknown construct %s", adapter.ID, wrapper.ConstructType), adapter.ID, cardType, "construct_type")
			} else {
				slots := contentSlots(construct.ContentOrder)
				if wrapper.DefaultSlot != "" && !slots[wrapper.DefaultSlot] {
					add("error", "UNKNOWN_WRAPPER_SLOT", fmt.Sprintf("adapter %s wrapper default slot %s is absent from construct %s content order", adapter.ID, wrapper.DefaultSlot, wrapper.ConstructType), adapter.ID, cardType, "default_slot")
				}
				for role, slot := range wrapper.SlotByRole {
					if !slots[slot] {
						add("error", "UNKNOWN_WRAPPER_SLOT", fmt.Sprintf("adapter %s wrapper role %s references absent slot %s", adapter.ID, role, slot), adapter.ID, cardType, "slot_by_role")
					}
				}
			}
		}
		caps := map[string]bool{}
		for _, c := range adapter.Capabilities {
			caps[c] = true
		}
		for _, mapping := range adapter.OperationMappings {
			if data.Operations.FindOperation(mapping.OperationKind) == nil {
				add("error", "UNKNOWN_OPERATION_MAPPING", fmt.Sprintf("adapter %s maps unknown operation %s", adapter.ID, mapping.OperationKind), adapter.ID, mapping.OperationKind, "operation_kind")
			}
			if !caps[mapping.OperationKind] {
				add("error", "UNDECLARED_CAPABILITY", fmt.Sprintf("adapter %s maps operation %s without declaring its capability", adapter.ID, mapping.OperationKind), adapter.ID, mapping.OperationKind, "capabilities")
			}
			construct, exists := adapter.Constructs[mapping.ConstructType]
			if !exists {
				add("error", "UNKNOWN_CONSTRUCT", fmt.Sprintf("adapter %s mapping references unknown construct %s", adapter.ID, mapping.ConstructType), adapter.ID, mapping.OperationKind, "construct_type")
				continue
			}
			ordered := map[string]bool{}
			for _, f := range construct.FieldOrder {
				ordered[f] = true
			}
			for _, f := range mapping.Fields {
				if !ordered[f.Target] {
					add("error", "FIELD_ORDER_MISSING", fmt.Sprintf("mapping target %s is absent from construct %s field order", f.Target, mapping.ConstructType), adapter.ID, mapping.OperationKind, "fields.target")
				}
			}
			if mapping.WrapperConstructType != "" {
				wrapperConstruct, wrapperExists := adapter.Constructs[mapping.WrapperConstructType]
				if !wrapperExists {
					add("error", "UNKNOWN_CONSTRUCT", fmt.Sprintf("adapter %s operation wrapper references unknown construct %s", adapter.ID, mapping.WrapperConstructType), adapter.ID, mapping.OperationKind, "wrapper_construct_type")
				} else {
					wrapperOrder := map[string]bool{}
					for _, field := range wrapperConstruct.FieldOrder {
						wrapperOrder[field] = true
					}
					for _, field := range mapping.WrapperFields {
						if !wrapperOrder[field.Target] {
							add("error", "FIELD_ORDER_MISSING", fmt.Sprintf("wrapper mapping target %s is absent from construct %s field order", field.Target, mapping.WrapperConstructType), adapter.ID, mapping.OperationKind, "wrapper_fields.target")
						}
					}
					if mapping.ChildSlot == "" || !contentSlots(wrapperConstruct.ContentOrder)[mapping.ChildSlot] {
						add("error", "UNKNOWN_CHILD_SLOT", fmt.Sprintf("operation %s child slot %q is absent from construct %s content order", mapping.OperationKind, mapping.ChildSlot, mapping.WrapperConstructType), adapter.ID, mapping.OperationKind, "child_slot")
					}
				}
			}
		}
		if adapter.Results.Collection == "" || adapter.Results.IDField == "" || adapter.Results.StatusField == "" {
			add("error", "RESULT_MAPPING_INCOMPLETE", fmt.Sprintf("adapter %s result mapping is incomplete", adapter.ID), adapter.ID, adapter.ID, "results")
		}
		for _, e := range adapter.FakeExecution.AssertionSequence {
			if _, ok := adapter.Results.StatusMap[e.Status]; !ok {
				add("error", "UNNORMALIZED_STATUS", fmt.Sprintf("fake evidence status %s is not normalized by result configuration", e.Status), adapter.ID, adapter.ID, "fake_execution.assertion_sequence")
			}
		}
		for scenarioID, scenario := range adapter.FakeExecution.Scenarios {
			if strings.TrimSpace(scenarioID) == "" {
				add("error", "FAKE_SCENARIO_ID", "fake execution scenario id is required", adapter.ID, adapter.ID, "fake_execution.scenarios")
			}
			for _, e := range scenario.AssertionSequence {
				if _, ok := adapter.Results.StatusMap[e.Status]; !ok {
					add("error", "UNNORMALIZED_STATUS", fmt.Sprintf("fake scenario %s status %s is not normalized by result configuration", scenarioID, e.Status), adapter.ID, scenarioID, "fake_execution.scenarios.assertion_sequence")
				}
			}
		}
		if adapter.Import.Format != "" {
			if adapter.Import.Format != "xml" {
				add("error", "IMPORT_FORMAT", fmt.Sprintf("adapter %s uses unsupported import format %q", adapter.ID, adapter.Import.Format), adapter.ID, adapter.ID, "import.format")
			}
			if adapter.Import.RootTag == "" || adapter.Import.StepContainer == "" {
				add("error", "IMPORT_MAPPING_INCOMPLETE", fmt.Sprintf("adapter %s import mapping requires root_tag and step_container", adapter.ID), adapter.ID, adapter.ID, "import")
			}
			seenTags := map[string]bool{}
			for _, step := range adapter.Import.StepMappings {
				if step.Tag == "" || step.CardType == "" || len(step.Operations) == 0 {
					add("error", "IMPORT_STEP_INCOMPLETE", "import step mapping requires tag, card_type, and operations", adapter.ID, step.Tag, "import.step_mappings")
				}
				if seenTags[step.Tag] {
					add("error", "DUPLICATE_IMPORT_TAG", fmt.Sprintf("adapter %s maps physical tag %s more than once", adapter.ID, step.Tag), adapter.ID, step.Tag, "import.step_mappings.tag")
				}
				seenTags[step.Tag] = true
				if data.Cards.FindCard(step.CardType) == nil {
					add("error", "UNKNOWN_IMPORT_CARD", fmt.Sprintf("import tag %s references unknown card type %s", step.Tag, step.CardType), adapter.ID, step.Tag, "import.step_mappings.card_type")
				}
				for _, operation := range step.Operations {
					if data.Operations.FindOperation(operation.Kind) == nil {
						add("error", "UNKNOWN_IMPORT_OPERATION", fmt.Sprintf("import tag %s recovers unknown operation %s", step.Tag, operation.Kind), adapter.ID, step.Tag, "import.step_mappings.operations.kind")
					}
					if operation.Role == "" || len(operation.Fields) == 0 {
						add("error", "IMPORT_OPERATION_INCOMPLETE", fmt.Sprintf("import operation %s for tag %s requires role and fields", operation.Kind, step.Tag), adapter.ID, step.Tag, "import.step_mappings.operations")
					}
				}
			}
		}
		for formatID, format := range adapter.ExternalResults {
			if format.Format != "xml" {
				add("error", "EXTERNAL_RESULT_FORMAT", fmt.Sprintf("external result format %s uses unsupported format %q", formatID, format.Format), adapter.ID, formatID, "external_results.format")
			}
			if format.RootTag == "" || format.StepCollection == "" || format.SummaryFields["status"] == "" || format.StepFields["status"] == "" {
				add("error", "EXTERNAL_RESULT_MAPPING_INCOMPLETE", fmt.Sprintf("external result format %s is incomplete", formatID), adapter.ID, formatID, "external_results")
			}
		}
	}
	runIDs := map[string]bool{}
	for _, profile := range data.RunProfiles.RunProfiles {
		if profile.ID == "" || profile.Name == "" || profile.AdapterID == "" || profile.Executor == "" {
			add("error", "RUN_PROFILE_INCOMPLETE", "run profile requires id, name, adapter_id, and executor", data.RunProfiles.ID, profile.ID, "run_profiles")
		}
		if runIDs[profile.ID] {
			add("error", "DUPLICATE_RUN_PROFILE", fmt.Sprintf("duplicate run profile %s", profile.ID), data.RunProfiles.ID, profile.ID, "run_profiles.id")
		}
		runIDs[profile.ID] = true
		adapter, ok := data.Adapters[profile.AdapterID]
		if !ok {
			add("error", "RUN_PROFILE_ADAPTER", fmt.Sprintf("run profile %s references unknown adapter %s", profile.ID, profile.AdapterID), data.RunProfiles.ID, profile.ID, "adapter_id")
			continue
		}
		if profile.Executor != "fake" {
			add("error", "RUN_PROFILE_EXECUTOR", fmt.Sprintf("the current engine supports executor fake; profile %s uses %s", profile.ID, profile.Executor), data.RunProfiles.ID, profile.ID, "executor")
		}
		if profile.Fixture != "" {
			if _, ok := adapter.FakeExecution.Scenarios[profile.Fixture]; !ok {
				add("error", "RUN_PROFILE_FIXTURE", fmt.Sprintf("run profile %s references unknown fixture %s", profile.ID, profile.Fixture), data.RunProfiles.ID, profile.ID, "fixture")
			}
		}
	}
	discoveryIDs := map[string]bool{}
	for _, profile := range data.RunProfiles.DiscoveryProfiles {
		if profile.ID == "" || profile.AdapterID == "" || len(profile.Roots) == 0 || len(profile.Patterns) == 0 || profile.ResultFormat == "" {
			add("error", "DISCOVERY_PROFILE_INCOMPLETE", "discovery profile requires id, adapter_id, roots, patterns, and result_format", data.RunProfiles.ID, profile.ID, "discovery_profiles")
		}
		if discoveryIDs[profile.ID] {
			add("error", "DUPLICATE_DISCOVERY_PROFILE", fmt.Sprintf("duplicate discovery profile %s", profile.ID), data.RunProfiles.ID, profile.ID, "discovery_profiles.id")
		}
		discoveryIDs[profile.ID] = true
		adapter, ok := data.Adapters[profile.AdapterID]
		if !ok {
			add("error", "DISCOVERY_PROFILE_ADAPTER", fmt.Sprintf("discovery profile %s references unknown adapter %s", profile.ID, profile.AdapterID), data.RunProfiles.ID, profile.ID, "adapter_id")
			continue
		}
		if _, ok := adapter.ExternalResults[profile.ResultFormat]; !ok {
			add("error", "DISCOVERY_RESULT_FORMAT", fmt.Sprintf("discovery profile %s references unknown result format %s", profile.ID, profile.ResultFormat), data.RunProfiles.ID, profile.ID, "result_format")
		}
	}
	return diagnostics
}
func contentSlots(order []string) map[string]bool {
	slots := map[string]bool{}
	for _, token := range order {
		parts := strings.SplitN(token, ":", 2)
		if len(parts) == 2 && parts[0] == "slot" {
			slots[parts[1]] = true
		}
	}
	return slots
}

func normalizedMaturity(value string) string {
	if strings.TrimSpace(value) == "" {
		return "approved"
	}
	return strings.ToLower(value)
}
