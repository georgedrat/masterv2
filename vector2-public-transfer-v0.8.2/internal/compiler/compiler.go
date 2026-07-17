package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"strings"

	"vector2/internal/config"
	"vector2/internal/model"
)

type operationBuild struct {
	Top    model.GeneratedConstruct
	Traces []model.TraceRecord
}

// Compile translates platform-bound semantic operations through adapter configuration.
// Card-local previews, effective fragments, and the complete artifact are all
// rendered through the same structured target model and renderer.
func Compile(doc *model.TestDocument, operations []model.BoundOperation, adapter config.Adapter) model.Compilation {
	return CompileWithProcedures(doc, operations, adapter, nil, nil)
}

func CompileWithProcedures(doc *model.TestDocument, operations []model.BoundOperation, adapter config.Adapter, procedures map[string]model.ProcedureDefinition, invocations []model.ProcedureInvocation) model.Compilation {
	result := model.Compilation{AdapterID: adapter.ID, AdapterVer: adapter.Version, SemanticOps: operations, CardViews: map[string]model.CardCompilationView{}}
	if doc == nil {
		result.Diagnostics = append(result.Diagnostics, model.Diagnostic{Stage: "adapter", Severity: "error", Message: "no semantic document is available for compilation"})
		return result
	}
	result.DocumentFields = buildDocumentFields(doc, doc.TestDefinition(), adapter, &result)
	byCard := map[string][]model.BoundOperation{}
	for _, op := range operations {
		byCard[op.CardID] = append(byCard[op.CardID], op)
	}
	invByCall := map[string]model.ProcedureInvocation{}
	for _, inv := range invocations {
		invByCall[inv.CallCardID] = inv
	}
	for _, card := range doc.Cards {
		if card.Type == "test_definition" {
			continue
		}
		if card.Type == "call" {
			wrapper, ok := adapter.CardWrapperMappings["call"]
			if !ok {
				result.Diagnostics = append(result.Diagnostics, model.Diagnostic{Stage: "adapter", Severity: "error", Message: "adapter has no Call Card mapping", EntityID: card.ID})
				continue
			}
			callConstruct := buildWrapper(doc, card, wrapper, adapter, &result)
			inv, exists := invByCall[card.ID]
			if exists {
				proc := procedures[inv.ProcedureID]
				for index, effectiveID := range inv.CardIDs {
					if proc.Document == nil || index+1 >= len(proc.Document.Cards) {
						continue
					}
					definition := proc.Document.Cards[index+1]
					effective := definition
					effective.ID = effectiveID
					innerWrapper, wrapped := adapter.CardWrapperMappings[definition.Type]
					if !wrapped {
						continue
					}
					inner := buildWrapper(proc.Document, effective, innerWrapper, adapter, &result)
					inner.CallCardID = card.ID
					inner.InvocationID = inv.InvocationID
					for _, op := range byCard[effectiveID] {
						built, ok := buildOperation(proc.Document, op, adapter, &result)
						if !ok {
							continue
						}
						slot := innerWrapper.SlotByRole[op.Role]
						if slot == "" {
							slot = innerWrapper.DefaultSlot
						}
						if slot == "" {
							slot = "operations"
						}
						addToSlot(&inner, slot, built.Top)
						for _, tr := range built.Traces {
							if tr.GeneratedID == built.Top.ID && tr.ParentGenerated == "" {
								tr.ParentGenerated = inner.ID
							}
							result.Trace = append(result.Trace, tr)
						}
					}
					addToSlot(&callConstruct, wrapper.DefaultSlot, inner)
				}
			}
			result.Constructs = append(result.Constructs, callConstruct)
			continue
		}
		appendCardConstructs(doc, card, byCard[card.ID], adapter, &result)
	}
	result.XML = renderDocument(adapter, result.DocumentFields, result.Constructs)
	applyTargetRanges(&result)
	for _, card := range doc.Cards {
		if card.Type == "test_definition" {
			continue
		}
		constructs := constructsForCard(result.Constructs, card.ID)
		result.CardViews[card.ID] = model.CardCompilationView{CardID: card.ID, LocalXML: renderFragment(adapter, cloneConstructs(constructs)), EffectiveXML: renderDocument(adapter, cloneFields(result.DocumentFields), cloneConstructs(constructs)), Constructs: constructs, Trace: traceForCard(result.Trace, card.ID), Provenance: provenanceForCard(result.Provenance, card.ID)}
	}
	hash := sha256.Sum256([]byte(result.XML))
	result.ArtifactHash = hex.EncodeToString(hash[:])
	return result
}

func appendCardConstructs(doc *model.TestDocument, card model.Card, ops []model.BoundOperation, adapter config.Adapter, result *model.Compilation) {
	wrapper, wrapped := adapter.CardWrapperMappings[card.Type]
	if wrapped {
		construct := buildWrapper(doc, card, wrapper, adapter, result)
		for _, op := range ops {
			built, ok := buildOperation(doc, op, adapter, result)
			if !ok {
				continue
			}
			slot := wrapper.SlotByRole[op.Role]
			if slot == "" {
				slot = wrapper.DefaultSlot
			}
			if slot == "" {
				slot = "operations"
			}
			addToSlot(&construct, slot, built.Top)
			for _, tr := range built.Traces {
				if tr.GeneratedID == built.Top.ID && tr.ParentGenerated == "" {
					tr.ParentGenerated = construct.ID
				}
				result.Trace = append(result.Trace, tr)
			}
		}
		result.Constructs = append(result.Constructs, construct)
		return
	}
	for _, op := range ops {
		built, ok := buildOperation(doc, op, adapter, result)
		if ok {
			result.Trace = append(result.Trace, built.Traces...)
			result.Constructs = append(result.Constructs, built.Top)
		}
	}
}

func buildDocumentFields(doc *model.TestDocument, testDef *model.Card, adapter config.Adapter, compilation *model.Compilation) []model.GeneratedField {
	values := map[string]model.GeneratedField{}
	for _, mapping := range adapter.Document.Fields {
		value, kind, sourcePath, sourceRange := resolve(mapping.Source, doc, cardValue(testDef), model.BoundOperation{})
		if value == "" && mapping.Default != "" {
			value, kind, sourcePath, sourceRange = mapping.Default, "adapter_default", "adapter.document.fields", model.SourceRange{}
		}
		provenance := model.FieldProvenance{GeneratedID: "document", TargetField: mapping.Target, Value: value, SourceKind: kind, SourcePath: sourcePath, CardID: cardID(testDef), SourceRange: sourceRange}
		values[mapping.Target] = model.GeneratedField{Name: mapping.Target, Value: value, Provenance: provenance}
		compilation.Provenance = append(compilation.Provenance, provenance)
	}
	return orderFields(adapter.Document.FieldOrder, values)
}

func buildWrapper(doc *model.TestDocument, card model.Card, wrapper config.CardWrapperMapping, adapter config.Adapter, compilation *model.Compilation) model.GeneratedConstruct {
	definition, exists := adapter.Constructs[wrapper.ConstructType]
	if !exists {
		compilation.Diagnostics = append(compilation.Diagnostics, model.Diagnostic{Stage: "adapter", Severity: "error", Message: fmt.Sprintf("adapter wrapper construct %q is not defined", wrapper.ConstructType), EntityID: card.ID})
	}
	generatedID := "gen-" + card.ID
	construct := model.GeneratedConstruct{ID: generatedID, Type: wrapper.ConstructType, Tag: definition.Tag, CardID: card.ID}
	values := map[string]model.GeneratedField{}
	for _, mapping := range wrapper.Fields {
		value, kind, path, sourceRange := resolve(mapping.Source, doc, card, model.BoundOperation{})
		if value == "" && mapping.Default != "" {
			value, kind, path, sourceRange = mapping.Default, "adapter_default", "adapter.card_wrapper_mappings", model.SourceRange{}
		}
		prov := model.FieldProvenance{GeneratedID: generatedID, TargetField: mapping.Target, Value: value, SourceKind: kind, SourcePath: path, CardID: card.ID, SourceRange: sourceRange}
		values[mapping.Target] = model.GeneratedField{Name: mapping.Target, Value: value, Provenance: prov}
		compilation.Provenance = append(compilation.Provenance, prov)
	}
	construct.Fields = orderFields(definition.FieldOrder, values)
	compilation.Trace = append(compilation.Trace, model.TraceRecord{CardID: card.ID, GeneratedID: generatedID, GeneratedType: wrapper.ConstructType, TraceRole: "card_wrapper", SourceRange: card.Range})
	return construct
}

func buildOperation(doc *model.TestDocument, operation model.BoundOperation, adapter config.Adapter, compilation *model.Compilation) (operationBuild, bool) {
	mapping := adapter.FindOperationMapping(operation.Kind)
	if mapping == nil {
		compilation.Diagnostics = append(compilation.Diagnostics, model.Diagnostic{Stage: "adapter", Severity: "error", Message: fmt.Sprintf("adapter %s has no mapping for operation %q", adapter.ID, operation.Kind), EntityID: operation.ID})
		return operationBuild{}, false
	}
	leaf, ok := buildMappedConstruct(doc, operation, mapping.ConstructType, mapping.Fields, adapter, compilation, "gen-"+operation.ID+"-1")
	if !ok {
		return operationBuild{}, false
	}
	traces := []model.TraceRecord{{CardID: operation.CardID, OperationID: operation.ID, GeneratedID: leaf.ID, GeneratedType: leaf.Type, TraceRole: "evidence", SourceRange: operation.SourceRange}}
	if mapping.WrapperConstructType == "" {
		return operationBuild{Top: leaf, Traces: traces}, true
	}
	wrapper, ok := buildMappedConstruct(doc, operation, mapping.WrapperConstructType, mapping.WrapperFields, adapter, compilation, "gen-"+operation.ID+"-wrapper")
	if !ok {
		return operationBuild{}, false
	}
	slot := mapping.ChildSlot
	if slot == "" {
		slot = "child"
	}
	addToSlot(&wrapper, slot, leaf)
	traces[0].ParentGenerated = wrapper.ID
	traces = append(traces, model.TraceRecord{CardID: operation.CardID, OperationID: operation.ID, CallCardID: operation.CallCardID, InvocationID: operation.InvocationID, GeneratedID: wrapper.ID, GeneratedType: wrapper.Type, TraceRole: "structure", SourceRange: operation.SourceRange})
	return operationBuild{Top: wrapper, Traces: traces}, true
}

func buildMappedConstruct(doc *model.TestDocument, operation model.BoundOperation, constructType string, mappings []config.FieldMapping, adapter config.Adapter, compilation *model.Compilation, generatedID string) (model.GeneratedConstruct, bool) {
	definition, exists := adapter.Constructs[constructType]
	if !exists {
		compilation.Diagnostics = append(compilation.Diagnostics, model.Diagnostic{Stage: "adapter", Severity: "error", Message: fmt.Sprintf("adapter construct %q is not defined", constructType), EntityID: operation.ID})
		return model.GeneratedConstruct{}, false
	}
	construct := model.GeneratedConstruct{ID: generatedID, Type: constructType, Tag: definition.Tag, CardID: operation.CardID, OperationID: operation.ID, CallCardID: operation.CallCardID, InvocationID: operation.InvocationID}
	values := map[string]model.GeneratedField{}
	for _, fieldMapping := range mappings {
		value, kind, sourcePath, sourceRange := resolve(fieldMapping.Source, doc, model.Card{}, operation)
		if value == "" && fieldMapping.Default != "" {
			value, kind, sourcePath, sourceRange = fieldMapping.Default, "adapter_default", "adapter.operation_mappings", model.SourceRange{}
		}
		if value == "" {
			compilation.Diagnostics = append(compilation.Diagnostics, model.Diagnostic{Stage: "adapter", Severity: "error", Message: fmt.Sprintf("generated field %s has no value from %s", fieldMapping.Target, fieldMapping.Source), EntityID: operation.ID})
		}
		provenance := model.FieldProvenance{GeneratedID: generatedID, TargetField: fieldMapping.Target, Value: value, SourceKind: kind, SourcePath: sourcePath, CardID: operation.CardID, OperationID: operation.ID, CallCardID: operation.CallCardID, InvocationID: operation.InvocationID, SourceRange: sourceRange}
		values[fieldMapping.Target] = model.GeneratedField{Name: fieldMapping.Target, Value: value, Provenance: provenance}
		compilation.Provenance = append(compilation.Provenance, provenance)
	}
	construct.Fields = orderFields(definition.FieldOrder, values)
	return construct, true
}

func resolve(source string, doc *model.TestDocument, card model.Card, operation model.BoundOperation) (string, string, string, model.SourceRange) {
	parts := strings.SplitN(source, ".", 2)
	if len(parts) != 2 {
		return "", "unknown", source, model.SourceRange{}
	}
	switch parts[0] {
	case "field":
		return operation.Fields[parts[1]], "semantic_field", operation.ID + "." + parts[1], fieldRange(doc, operation.ID, parts[1])
	case "binding":
		return operation.Binding[parts[1]], "platform_binding", operation.ID + ".binding." + parts[1], operation.SourceRange
	case "card":
		switch parts[1] {
		case "id":
			return card.ID, "card", card.ID + ".id", card.Range
		case "name":
			return card.Name, "card", card.ID + ".name", fieldRange(doc, card.ID, "name")
		default:
			if strings.HasPrefix(parts[1], "field.") {
				name := strings.TrimPrefix(parts[1], "field.")
				return card.Fields[name], "card_field", card.ID + "." + name, fieldRange(doc, card.ID, name)
			}
		}
	case "test":
		test := doc.TestDefinition()
		if test == nil {
			return "", "unknown", source, model.SourceRange{}
		}
		switch parts[1] {
		case "id":
			return test.ID, "test", test.ID + ".id", test.Range
		case "name":
			return test.Name, "test", test.ID + ".name", fieldRange(doc, test.ID, "name")
		default:
			if strings.HasPrefix(parts[1], "field.") {
				name := strings.TrimPrefix(parts[1], "field.")
				return test.Fields[name], "test_field", test.ID + "." + name, fieldRange(doc, test.ID, name)
			}
		}
	}
	return "", "unknown", source, model.SourceRange{}
}

func fieldRange(doc *model.TestDocument, entityID, field string) model.SourceRange {
	if doc == nil {
		return model.SourceRange{}
	}
	for _, source := range doc.FieldSources {
		if source.EntityID == entityID && source.Field == field {
			return source.Range
		}
	}
	return model.SourceRange{}
}

func orderFields(order []string, values map[string]model.GeneratedField) []model.GeneratedField {
	fields := make([]model.GeneratedField, 0, len(values))
	seen := map[string]bool{}
	for _, name := range order {
		if value, exists := values[name]; exists {
			fields = append(fields, value)
			seen[name] = true
		}
	}
	for name, value := range values {
		if !seen[name] {
			fields = append(fields, value)
		}
	}
	return fields
}

func addToSlot(construct *model.GeneratedConstruct, name string, child model.GeneratedConstruct) {
	for i := range construct.Slots {
		if construct.Slots[i].Name == name {
			construct.Slots[i].Children = append(construct.Slots[i].Children, child)
			return
		}
	}
	construct.Slots = append(construct.Slots, model.GeneratedSlot{Name: name, Children: []model.GeneratedConstruct{child}})
}

func renderDocument(adapter config.Adapter, fields []model.GeneratedField, constructs []model.GeneratedConstruct) string {
	r := newRenderer(adapter)
	r.write(`<?xml version="1.0" encoding="UTF-8"?>`)
	r.openRoot(adapter.Document.RootTag)
	for i := range fields {
		r.renderField(&fields[i], 1)
	}
	for i := range constructs {
		r.renderConstruct(&constructs[i], 1)
	}
	r.closeRoot(adapter.Document.RootTag)
	return r.String()
}

func renderFragment(adapter config.Adapter, constructs []model.GeneratedConstruct) string {
	r := newRenderer(adapter)
	for i := range constructs {
		r.renderConstruct(&constructs[i], 0)
	}
	return r.String()
}

type renderer struct {
	buffer  bytes.Buffer
	line    int
	adapter config.Adapter
}

func newRenderer(adapter config.Adapter) *renderer { return &renderer{line: 1, adapter: adapter} }
func (r *renderer) String() string                 { return r.buffer.String() }
func (r *renderer) write(value string)             { r.buffer.WriteString(value + "\n"); r.line++ }
func (r *renderer) openRoot(tag string)            { r.write("<" + tag + ">") }
func (r *renderer) closeRoot(tag string)           { r.write("</" + tag + ">") }

func (r *renderer) renderField(field *model.GeneratedField, depth int) {
	start := r.line
	var b bytes.Buffer
	b.WriteString(strings.Repeat("  ", depth) + "<" + field.Name + ">")
	_ = xml.EscapeText(&b, []byte(field.Value))
	b.WriteString("</" + field.Name + ">")
	r.write(b.String())
	field.Provenance.TargetRange = model.SourceRange{StartLine: start, EndLine: start}
}

func (r *renderer) renderConstruct(construct *model.GeneratedConstruct, depth int) {
	start := r.line
	indent := strings.Repeat("  ", depth)
	var open bytes.Buffer
	open.WriteString(indent + "<" + construct.Tag + ` id="`)
	_ = xml.EscapeText(&open, []byte(construct.ID))
	open.WriteString(`">`)
	r.write(open.String())

	definition := r.adapter.Constructs[construct.Type]
	seenFields := map[string]bool{}
	seenSlots := map[string]bool{}
	for _, token := range definition.ContentOrder {
		parts := strings.SplitN(token, ":", 2)
		if len(parts) != 2 {
			continue
		}
		switch parts[0] {
		case "field":
			if field := findField(construct, parts[1]); field != nil {
				r.renderField(field, depth+1)
				seenFields[parts[1]] = true
			}
		case "slot":
			if slot := findSlot(construct, parts[1]); slot != nil {
				for i := range slot.Children {
					r.renderConstruct(&slot.Children[i], depth+1)
				}
				seenSlots[parts[1]] = true
			}
		}
	}
	for i := range construct.Fields {
		if !seenFields[construct.Fields[i].Name] {
			r.renderField(&construct.Fields[i], depth+1)
		}
	}
	for i := range construct.Slots {
		if seenSlots[construct.Slots[i].Name] {
			continue
		}
		for j := range construct.Slots[i].Children {
			r.renderConstruct(&construct.Slots[i].Children[j], depth+1)
		}
	}
	if len(construct.Slots) == 0 {
		for i := range construct.Children {
			r.renderConstruct(&construct.Children[i], depth+1)
		}
	}
	r.write(indent + "</" + construct.Tag + ">")
	construct.TargetRange = model.SourceRange{StartLine: start, EndLine: r.line - 1}
}

func findField(construct *model.GeneratedConstruct, name string) *model.GeneratedField {
	for i := range construct.Fields {
		if construct.Fields[i].Name == name {
			return &construct.Fields[i]
		}
	}
	return nil
}
func findSlot(construct *model.GeneratedConstruct, name string) *model.GeneratedSlot {
	for i := range construct.Slots {
		if construct.Slots[i].Name == name {
			return &construct.Slots[i]
		}
	}
	return nil
}

func applyTargetRanges(compilation *model.Compilation) {
	constructRanges := map[string]model.SourceRange{}
	fieldRanges := map[string]model.SourceRange{}
	for _, field := range compilation.DocumentFields {
		fieldRanges[field.Provenance.GeneratedID+"|"+field.Name] = field.Provenance.TargetRange
	}
	var walk func([]model.GeneratedConstruct)
	walk = func(constructs []model.GeneratedConstruct) {
		for _, construct := range constructs {
			constructRanges[construct.ID] = construct.TargetRange
			for _, field := range construct.Fields {
				fieldRanges[construct.ID+"|"+field.Name] = field.Provenance.TargetRange
			}
			for _, slot := range construct.Slots {
				walk(slot.Children)
			}
			if len(construct.Slots) == 0 {
				walk(construct.Children)
			}
		}
	}
	walk(compilation.Constructs)
	for i := range compilation.Trace {
		compilation.Trace[i].TargetRange = constructRanges[compilation.Trace[i].GeneratedID]
	}
	for i := range compilation.Provenance {
		compilation.Provenance[i].TargetRange = fieldRanges[compilation.Provenance[i].GeneratedID+"|"+compilation.Provenance[i].TargetField]
	}
}

func constructsForCard(constructs []model.GeneratedConstruct, cardID string) []model.GeneratedConstruct {
	var out []model.GeneratedConstruct
	for _, construct := range constructs {
		if construct.CardID == cardID {
			out = append(out, construct)
		}
	}
	return out
}
func traceForCard(records []model.TraceRecord, cardID string) []model.TraceRecord {
	var out []model.TraceRecord
	for _, record := range records {
		if record.CardID == cardID {
			out = append(out, record)
		}
	}
	return out
}
func provenanceForCard(records []model.FieldProvenance, cardID string) []model.FieldProvenance {
	var out []model.FieldProvenance
	for _, record := range records {
		if record.CardID == cardID {
			out = append(out, record)
		}
	}
	return out
}

func cloneFields(fields []model.GeneratedField) []model.GeneratedField {
	return append([]model.GeneratedField(nil), fields...)
}
func cloneConstructs(constructs []model.GeneratedConstruct) []model.GeneratedConstruct {
	out := make([]model.GeneratedConstruct, len(constructs))
	copy(out, constructs)
	for i := range out {
		out[i].Fields = append([]model.GeneratedField(nil), out[i].Fields...)
		out[i].Children = cloneConstructs(out[i].Children)
		out[i].Slots = make([]model.GeneratedSlot, len(constructs[i].Slots))
		for j := range constructs[i].Slots {
			out[i].Slots[j] = model.GeneratedSlot{Name: constructs[i].Slots[j].Name, Children: cloneConstructs(constructs[i].Slots[j].Children)}
		}
	}
	return out
}
func cardValue(card *model.Card) model.Card {
	if card == nil {
		return model.Card{}
	}
	return *card
}
func cardID(card *model.Card) string {
	if card == nil {
		return ""
	}
	return card.ID
}
