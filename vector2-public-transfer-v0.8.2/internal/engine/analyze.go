package engine

import (
	"fmt"
	"strconv"
	"strings"

	"vector2/internal/config"
	"vector2/internal/model"
)

type Analysis struct {
	Platform    config.Platform             `json:"platform"`
	CardStates  []model.CardState           `json:"card_states"`
	Operations  []model.BoundOperation      `json:"operations"`
	Invocations []model.ProcedureInvocation `json:"invocations,omitempty"`
	Diagnostics []model.Diagnostic          `json:"diagnostics"`
}

var allowedKnowledge = map[string]bool{"known": true, "assumed": true, "verified": true, "expected": true, "inferred": true, "unknown": true, "ambiguous": true, "conflicting": true}

func Analyze(doc *model.TestDocument, registry *config.RegistryData) Analysis {
	return AnalyzeWithProcedures(doc, registry, nil)
}

func AnalyzeWithProcedures(doc *model.TestDocument, registry *config.RegistryData, procedures map[string]model.ProcedureDefinition) Analysis {
	a := Analysis{}
	if doc == nil {
		a.Diagnostics = append(a.Diagnostics, model.Diagnostic{Stage: "semantic", Severity: "error", Message: "no semantic model is available"})
		return a
	}
	a.Diagnostics = append(a.Diagnostics, doc.Diagnostics...)
	if len(doc.Cards) == 0 || doc.Cards[0].Type != "test_definition" {
		a.Diagnostics = append(a.Diagnostics, model.Diagnostic{Stage: "semantic", Severity: "error", Message: "the first card must be a Test Definition Card"})
		return a
	}
	td := &doc.Cards[0]
	platformID, platformVersion := splitReference(td.Fields["platform"])
	platform, ok := registry.Platforms[platformID]
	if !ok {
		a.Diagnostics = append(a.Diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("platform %q is not loaded", platformID), EntityID: td.ID})
		return a
	}
	if platformVersion != "" && platform.Version != platformVersion {
		a.Diagnostics = append(a.Diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("test requires platform %s@%s but loaded version is %s", platformID, platformVersion, platform.Version), EntityID: td.ID})
		return a
	}
	a.Platform = platform
	state := model.PlatformState{Displays: map[string]model.StateValue{}}
	for _, d := range platform.Displays {
		state.Displays[d.ID] = model.StateValue{Value: "unknown", Knowledge: "unknown", Source: td.ID}
	}
	for _, decl := range td.InitialStates {
		display := platform.FindDisplay(decl.DisplayID)
		if display == nil {
			a.Diagnostics = append(a.Diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("initial state references unknown display %q", decl.DisplayID), EntityID: td.ID})
			continue
		}
		knowledge := strings.ToLower(strings.TrimSpace(decl.Knowledge))
		if knowledge == "" {
			knowledge = "assumed"
		}
		if !allowedKnowledge[knowledge] {
			a.Diagnostics = append(a.Diagnostics, model.Diagnostic{Stage: "semantic", Severity: "error", Message: fmt.Sprintf("unsupported state knowledge %q", knowledge), EntityID: td.ID})
			continue
		}
		if knowledge == "unknown" || decl.Screen == "unknown" || decl.Screen == "" {
			state.Displays[decl.DisplayID] = model.StateValue{Value: "unknown", Knowledge: "unknown", Source: td.ID}
			continue
		}
		if display.FindScreen(decl.Screen) == nil {
			a.Diagnostics = append(a.Diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("display %s has no screen %q", decl.DisplayID, decl.Screen), EntityID: td.ID})
			continue
		}
		state.Displays[decl.DisplayID] = model.StateValue{Value: decl.Screen, Knowledge: knowledge, Source: td.ID}
	}
	a.CardStates = append(a.CardStates, model.CardState{CardID: td.ID, Before: copyState(state), After: copyState(state)})
	for i := 1; i < len(doc.Cards); i++ {
		card := doc.Cards[i]
		if card.Type == "call" {
			processCall(&a, card, registry, procedures, &state)
			continue
		}
		processCard(&a, card, card.ID, "", "", registry, &state)
	}
	return a
}

func processCall(a *Analysis, call model.Card, registry *config.RegistryData, procedures map[string]model.ProcedureDefinition, state *model.PlatformState) {
	before := copyState(*state)
	diags := []model.Diagnostic{}
	procID, rev, inv := call.Fields["procedure"], call.Fields["revision"], call.Fields["invocation"]
	if inv == "" {
		inv = "inv-" + strings.TrimPrefix(call.ID, "card-")
	}
	proc, ok := procedures[procID]
	if !ok {
		diags = append(diags, model.Diagnostic{Stage: "semantic", Severity: "error", Message: fmt.Sprintf("call references unavailable procedure %q", procID), EntityID: call.ID})
		a.Diagnostics = append(a.Diagnostics, diags...)
		a.CardStates = append(a.CardStates, model.CardState{CardID: call.ID, Before: before, After: copyState(*state), Diagnostics: diags})
		return
	}
	if proc.Revision != rev {
		diags = append(diags, model.Diagnostic{Stage: "semantic", Severity: "error", Message: fmt.Sprintf("call pins %s@%s but loaded revision is %s", procID, rev, proc.Revision), EntityID: call.ID})
	}
	for display, required := range proc.Contract.Requires {
		current := state.Displays[display]
		if current.Value != required.Value {
			diags = append(diags, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("call requires %s on %s but timeline state is %s", required.Value, display, current.Value), EntityID: call.ID})
		}
	}
	childIDs := []string{}
	if len(diags) == 0 && proc.Document != nil {
		for i := 1; i < len(proc.Document.Cards); i++ {
			c := proc.Document.Cards[i]
			effective := inv + "::" + c.ID
			childIDs = append(childIDs, effective)
			processCard(a, c, effective, call.ID, inv, registry, state)
		}
	}
	for display, expected := range proc.Contract.Ensures {
		actual := state.Displays[display]
		if actual.Value != expected.Value {
			diags = append(diags, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("procedure contract ensures %s on %s but produced %s", expected.Value, display, actual.Value), EntityID: call.ID})
		}
	}
	for _, display := range proc.Contract.Preserves {
		if state.Displays[display].Value != before.Displays[display].Value {
			diags = append(diags, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("procedure contract preserves %s but state changed", display), EntityID: call.ID})
		}
	}
	a.Diagnostics = append(a.Diagnostics, diags...)
	after := copyState(*state)
	a.CardStates = append(a.CardStates, model.CardState{CardID: call.ID, Before: before, After: after, Diagnostics: diags})
	a.Invocations = append(a.Invocations, model.ProcedureInvocation{CallCardID: call.ID, InvocationID: inv, ProcedureID: procID, Revision: rev, CardIDs: childIDs, Before: before, After: after})
}

func processCard(a *Analysis, card model.Card, effectiveID, callID, invocationID string, registry *config.RegistryData, state *model.PlatformState) {
	cardDef := registry.Cards.FindCard(card.Type)
	diags := []model.Diagnostic{}
	before := copyState(*state)
	if cardDef == nil {
		diags = append(diags, model.Diagnostic{Stage: "semantic", Severity: "error", Message: fmt.Sprintf("unknown card type %q", card.Type), EntityID: effectiveID})
	}
	if cardDef != nil && cardDef.AnnotationEmission == "before_operations" {
		for _, ann := range card.Annotations {
			id := ann.ID
			if invocationID != "" {
				id = invocationID + "::" + ann.ID
			}
			a.Operations = append(a.Operations, model.BoundOperation{CardID: effectiveID, DefinitionCardID: card.ID, DefinitionOperationID: ann.ID, CallCardID: callID, InvocationID: invocationID, ID: id, Kind: "annotation", Role: "rationale", Fields: map[string]string{"content": ann.Content, "scope": ann.Scope, "target": ann.Target}, SourceType: "annotation", SourceRange: ann.Range})
		}
	}
	roles := map[string]bool{}
	for _, op := range card.Operations {
		roles[op.Role] = true
		id := op.ID
		if invocationID != "" {
			id = invocationID + "::" + op.ID
		}
		bound := model.BoundOperation{CardID: effectiveID, DefinitionCardID: card.ID, DefinitionOperationID: op.ID, CallCardID: callID, InvocationID: invocationID, ID: id, Kind: op.Kind, Role: op.Role, Fields: copyFields(op.Fields), Binding: map[string]string{}, SourceType: "operation", SourceRange: op.Range}
		def := registry.Operations.FindOperation(op.Kind)
		if def == nil {
			diags = append(diags, model.Diagnostic{Stage: "semantic", Severity: "error", Message: fmt.Sprintf("unknown operation kind %q", op.Kind), EntityID: id})
			a.Operations = append(a.Operations, bound)
			continue
		}
		if cardDef != nil && !contains(cardDef.AllowedOperations, op.Kind) {
			diags = append(diags, model.Diagnostic{Stage: "semantic", Severity: "error", Message: fmt.Sprintf("operation %q is not allowed in card type %q", op.Kind, card.Type), EntityID: id})
		}
		for _, required := range def.RequiredFields {
			if strings.TrimSpace(op.Fields[required]) == "" {
				diags = append(diags, model.Diagnostic{Stage: "semantic", Severity: "error", Message: fmt.Sprintf("required field %q is missing", required), EntityID: id})
			}
		}
		switch op.Kind {
		case "display_control":
			applyDisplayControl(a.Platform, op, &bound, state, &diags)
		case "fixed_wait":
			if duration, err := strconv.Atoi(op.Fields["duration_ms"]); err != nil || duration < 0 {
				diags = append(diags, model.Diagnostic{Stage: "semantic", Severity: "error", Message: "duration_ms must be a non-negative integer", EntityID: id})
			}
		case "display_assertion":
			validateDisplayAssertion(a.Platform, op, *state, &bound, &diags)
		}
		a.Operations = append(a.Operations, bound)
	}
	if cardDef != nil {
		for _, role := range cardDef.RequiredRoles {
			if !roles[role] {
				diags = append(diags, model.Diagnostic{Stage: "semantic", Severity: "error", Message: fmt.Sprintf("card requires an operation with role %q", role), EntityID: effectiveID})
			}
		}
	}
	a.Diagnostics = append(a.Diagnostics, diags...)
	a.CardStates = append(a.CardStates, model.CardState{CardID: effectiveID, DefinitionID: card.ID, CallCardID: callID, InvocationID: invocationID, Before: before, After: copyState(*state), Diagnostics: diags})
}

func applyDisplayControl(platform config.Platform, operation model.Operation, bound *model.BoundOperation, state *model.PlatformState, diagnostics *[]model.Diagnostic) {
	displayID, sourceScreen, controlID := operation.Fields["display"], operation.Fields["screen"], operation.Fields["control"]
	display := platform.FindDisplay(displayID)
	if display == nil {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("unknown display %q", displayID), EntityID: operation.ID})
		return
	}
	current := state.Displays[displayID]
	if sourceScreen != "" {
		if current.Value == "unknown" {
			*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("operation requires %s on %s, but timeline state is unknown", sourceScreen, displayID), EntityID: operation.ID})
		} else if current.Value != sourceScreen {
			*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("operation expects %s on %s, but timeline state is %s", sourceScreen, displayID, current.Value), EntityID: operation.ID})
		}
	}
	screen := display.FindScreen(sourceScreen)
	if screen == nil {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("display %s has no source screen %q", displayID, sourceScreen), EntityID: operation.ID})
		return
	}
	bound.Binding["source_screen_maturity"] = normalizedMaturity(screen.Maturity)
	if controlID == "" {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: "select a display control", EntityID: operation.ID})
		return
	}
	binding := screen.FindControl(controlID)
	if binding == nil {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("control %s is not defined on %s / %s", controlID, displayID, sourceScreen), EntityID: operation.ID})
		state.Displays[displayID] = model.StateValue{Value: "unknown", Knowledge: "unknown", Source: operation.ID}
		return
	}
	bound.Binding["label"], bound.Binding["semantic_action"], bound.Binding["transition"], bound.Binding["maturity"] = binding.Label, binding.SemanticAction, binding.Transition, normalizedMaturity(binding.Maturity)
	if binding.Transition == "" {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "warning", Message: fmt.Sprintf("control %s has an unresolved transition in the %s platform model", controlID, normalizedMaturity(binding.Maturity)), EntityID: operation.ID})
		state.Displays[displayID] = model.StateValue{Value: "unknown", Knowledge: "unknown", Source: operation.ID}
	} else if display.FindScreen(binding.Transition) == nil {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("configured transition points to unknown screen %q", binding.Transition), EntityID: operation.ID})
		state.Displays[displayID] = model.StateValue{Value: "unknown", Knowledge: "unknown", Source: operation.ID}
	} else {
		state.Displays[displayID] = model.StateValue{Value: binding.Transition, Knowledge: "expected", Source: operation.ID}
	}
	for _, effect := range binding.Effects {
		applyStateEffect(platform, effect, operation.ID, state, diagnostics)
	}
}

func applyStateEffect(platform config.Platform, effect config.StateEffect, source string, state *model.PlatformState, diagnostics *[]model.Diagnostic) {
	display := platform.FindDisplay(effect.DisplayID)
	if display == nil {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("state effect references unknown display %q", effect.DisplayID), EntityID: source})
		return
	}
	knowledge := strings.ToLower(strings.TrimSpace(effect.Knowledge))
	if knowledge == "" {
		knowledge = "expected"
	}
	if !allowedKnowledge[knowledge] {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("state effect uses unsupported knowledge %q", knowledge), EntityID: source})
		return
	}
	if knowledge == "unknown" || effect.Screen == "" || effect.Screen == "unknown" {
		state.Displays[effect.DisplayID] = model.StateValue{Value: "unknown", Knowledge: "unknown", Source: source}
		return
	}
	if display.FindScreen(effect.Screen) == nil {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("state effect points %s to unknown screen %q", effect.DisplayID, effect.Screen), EntityID: source})
		state.Displays[effect.DisplayID] = model.StateValue{Value: "unknown", Knowledge: "unknown", Source: source}
		return
	}
	state.Displays[effect.DisplayID] = model.StateValue{Value: effect.Screen, Knowledge: knowledge, Source: source}
}

func validateDisplayAssertion(platform config.Platform, operation model.Operation, state model.PlatformState, bound *model.BoundOperation, diagnostics *[]model.Diagnostic) {
	displayID := operation.Fields["display"]
	display := platform.FindDisplay(displayID)
	if display == nil {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("unknown assertion display %q", displayID), EntityID: operation.ID})
		return
	}
	current := state.Displays[displayID]
	bound.Binding["state_value"], bound.Binding["state_knowledge"] = current.Value, current.Knowledge
	if current.Value == "" || current.Value == "unknown" {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("cannot validate element %q because %s screen is unknown", operation.Fields["element"], displayID), EntityID: operation.ID})
		return
	}
	screen := display.FindScreen(current.Value)
	if screen == nil {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("current screen %q is not modeled on %s", current.Value, displayID), EntityID: operation.ID})
		return
	}
	element := screen.FindElement(operation.Fields["element"])
	if element == nil {
		*diagnostics = append(*diagnostics, model.Diagnostic{Stage: "platform", Severity: "error", Message: fmt.Sprintf("element %q is not defined on %s / %s", operation.Fields["element"], displayID, current.Value), EntityID: operation.ID})
		return
	}
	bound.Binding["screen_maturity"], bound.Binding["element_maturity"], bound.Binding["modeled_value"] = normalizedMaturity(screen.Maturity), normalizedMaturity(element.Maturity), element.Value
}

func normalizedMaturity(value string) string {
	if strings.TrimSpace(value) == "" {
		return "approved"
	}
	return strings.ToLower(value)
}
func splitReference(value string) (string, string) {
	parts := strings.SplitN(value, "@", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return value, ""
}
func copyState(source model.PlatformState) model.PlatformState {
	c := model.PlatformState{Displays: map[string]model.StateValue{}}
	for k, v := range source.Displays {
		c.Displays[k] = v
	}
	return c
}
func copyFields(source map[string]string) map[string]string {
	c := map[string]string{}
	for k, v := range source {
		c[k] = v
	}
	return c
}
func contains(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}
