package importer

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"vector2/internal/config"
	"vector2/internal/intent"
	"vector2/internal/model"
)

const Version = "vector-importer/v1"

type xmlNode struct {
	Name     xml.Name
	Attrs    []xml.Attr
	Text     string
	Children []*xmlNode
}

type ImportResult struct {
	IntentText string
	Record     model.MigrationRecord
}

func ImportXML(source []byte, filename, originalPath, snapshotPath, migrationID string, adapter config.Adapter) (ImportResult, error) {
	if adapter.Import.Format != "xml" {
		return ImportResult{}, fmt.Errorf("adapter %s does not declare an XML import definition", adapter.ID)
	}
	root, err := parseXML(source)
	if err != nil {
		return ImportResult{}, fmt.Errorf("parse legacy XML: %w", err)
	}
	if adapter.Import.RootTag != "" && root.Name.Local != adapter.Import.RootTag {
		return ImportResult{}, fmt.Errorf("expected root %s but found %s", adapter.Import.RootTag, root.Name.Local)
	}
	container := findPath(root, adapter.Import.StepContainer)
	if container == nil {
		return ImportResult{}, fmt.Errorf("step container %q was not found", adapter.Import.StepContainer)
	}
	mappingByTag := map[string]config.StepImportMapping{}
	for _, mapping := range adapter.Import.StepMappings {
		mappingByTag[mapping.Tag] = mapping
	}

	sourceHash := hashBytes(source)
	record := model.MigrationRecord{
		ID: migrationID,
		Source: model.MigrationSourceRecord{
			ID: migrationID + "-source", Filename: filename, OriginalPath: originalPath, SnapshotPath: snapshotPath,
			Hash: sourceHash, AdapterID: adapter.ID, AdapterVersion: adapter.Version, ImporterVersion: Version,
			ImportedAt: time.Now().UTC().Format(time.RFC3339Nano),
		},
	}

	testID := valueOrDefault(pathText(root, adapter.Import.Test.IDPath), adapter.Import.Test.DefaultID)
	if testID == "" {
		testID = "imported-test-" + shortHash(sourceHash)
	}
	testName := valueOrDefault(pathText(root, adapter.Import.Test.NamePath), adapter.Import.Test.DefaultName)
	if testName == "" {
		testName = "Imported Legacy Procedure"
	}
	platform := valueOrDefault(pathText(root, adapter.Import.Test.PlatformPath), adapter.Import.Test.Platform)
	if platform == "" {
		return ImportResult{}, fmt.Errorf("import definition did not resolve a platform")
	}

	cards := []model.Card{}
	for index, step := range container.Children {
		record.TotalSteps++
		mapping, mapped := mappingByTag[step.Name.Local]
		idPath := mapping.IDPath
		if strings.TrimSpace(idPath) == "" {
			idPath = "STEP_ID"
		}
		physicalID := pathText(step, idPath)
		if physicalID == "" {
			physicalID = fmt.Sprintf("step-%03d", index+1)
		}
		cardID := uniqueCardID(cards, "imported-"+sanitizeID(physicalID))
		stepRecord := model.ImportedStepRecord{
			RecordID: migrationID + "-step-" + fmt.Sprintf("%03d", index+1), CardID: cardID,
			PhysicalID: physicalID, Tag: step.Name.Local, Order: index + 1, Composite: mapped && mapping.Composite,
			RawFragment: renderNode(step), AllFields: flattenFields(step), UnmappedFields: map[string]string{},
		}
		if !mapped {
			stepRecord.Diagnostics = append(stepRecord.Diagnostics, model.Diagnostic{Stage: "import", Severity: "error", Message: fmt.Sprintf("no import mapping for physical tag %s", step.Name.Local), EntityID: physicalID})
			stepRecord.UnmappedFields = stepRecord.AllFields
			record.UnmappedFieldCount += len(stepRecord.UnmappedFields)
			card := model.Card{ID: cardID, Type: "imported_atomic", Name: "Unresolved " + step.Name.Local, Fields: map[string]string{
				"migration_record": migrationID, "source_record": stepRecord.RecordID, "physical_step_id": physicalID, "physical_tag": step.Name.Local,
				"physical_order": fmt.Sprintf("%d", index+1), "maturity": "unresolved_import", "source_hash": sourceHash,
			}}
			cards = append(cards, card)
			record.Steps = append(record.Steps, stepRecord)
			continue
		}
		record.MappedSteps++
		if mapping.Composite {
			record.CompositeSteps++
		}
		cardType := mapping.CardType
		if cardType == "" {
			if mapping.Composite {
				cardType = "imported_composite"
			} else {
				cardType = "imported_atomic"
			}
		}
		card := model.Card{ID: cardID, Type: cardType, Name: mapping.Name, Fields: map[string]string{}}
		if card.Name == "" {
			card.Name = "Imported " + step.Name.Local
		}
		card.Fields["migration_record"] = migrationID
		card.Fields["source_record"] = stepRecord.RecordID
		card.Fields["physical_step_id"] = physicalID
		card.Fields["physical_tag"] = step.Name.Local
		card.Fields["physical_order"] = fmt.Sprintf("%d", index+1)
		card.Fields["maturity"] = cardType
		card.Fields["source_hash"] = sourceHash
		mappedPaths := map[string]bool{idPath: true}
		for opIndex, operationMap := range mapping.Operations {
			node := step
			if strings.TrimSpace(operationMap.NodePath) != "" && operationMap.NodePath != "." {
				node = findPath(step, operationMap.NodePath)
			}
			if node == nil {
				stepRecord.Diagnostics = append(stepRecord.Diagnostics, model.Diagnostic{Stage: "import", Severity: "warning", Message: fmt.Sprintf("operation node %q was not found", operationMap.NodePath), EntityID: physicalID})
				continue
			}
			opID := cardID + "-op-" + fmt.Sprintf("%02d", opIndex+1)
			op := model.Operation{ID: opID, Kind: operationMap.Kind, Role: operationMap.Role, Fields: map[string]string{}}
			for _, field := range operationMap.Fields {
				value := pathText(node, field.Path)
				if value == "" {
					value = field.Default
				}
				op.Fields[field.Target] = value
				op.Fields["derived_from"] = stepRecord.RecordID
				fullPath := joinPath(operationMap.NodePath, field.Path)
				mappedPaths[fullPath] = true
				stepRecord.MappedPaths = append(stepRecord.MappedPaths, fullPath)
			}
			card.Operations = append(card.Operations, op)
			stepRecord.RecoveredOperations = append(stepRecord.RecoveredOperations, opID)
		}
		for key, value := range stepRecord.AllFields {
			if !mappedPaths[key] {
				stepRecord.UnmappedFields[key] = value
				record.UnmappedFieldCount++
			}
		}
		if len(stepRecord.UnmappedFields) > 0 {
			keys := make([]string, 0, len(stepRecord.UnmappedFields))
			for key := range stepRecord.UnmappedFields {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			card.Fields["unmapped_fields"] = strings.Join(keys, ",")
		}
		cards = append(cards, card)
		record.Steps = append(record.Steps, stepRecord)
	}
	if record.TotalSteps > 0 {
		record.PhysicalFidelityPct = record.MappedSteps * 100 / record.TotalSteps
	}
	intentText := intent.RenderImportedTest(testID, testName, platform, adapter.Import.InitialStates, migrationID, cards)
	return ImportResult{IntentText: intentText, Record: record}, nil
}

func parseXML(source []byte) (*xmlNode, error) {
	decoder := xml.NewDecoder(bytes.NewReader(source))
	var root *xmlNode
	stack := []*xmlNode{}
	for {
		token, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		switch value := token.(type) {
		case xml.StartElement:
			node := &xmlNode{Name: value.Name, Attrs: append([]xml.Attr(nil), value.Attr...)}
			if len(stack) == 0 {
				root = node
			} else {
				stack[len(stack)-1].Children = append(stack[len(stack)-1].Children, node)
			}
			stack = append(stack, node)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].Text += string(value)
			}
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("document is empty")
	}
	return root, nil
}

func findPath(node *xmlNode, path string) *xmlNode {
	if node == nil {
		return nil
	}
	path = strings.Trim(strings.TrimSpace(path), "/")
	if path == "" || path == "." {
		return node
	}
	current := node
	for _, part := range strings.Split(path, "/") {
		found := (*xmlNode)(nil)
		for _, child := range current.Children {
			if child.Name.Local == part {
				found = child
				break
			}
		}
		if found == nil {
			return nil
		}
		current = found
	}
	return current
}

func pathText(node *xmlNode, path string) string {
	found := findPath(node, path)
	if found == nil {
		return ""
	}
	return strings.TrimSpace(found.Text)
}

func flattenFields(node *xmlNode) map[string]string {
	out := map[string]string{}
	var walk func(*xmlNode, string)
	walk = func(n *xmlNode, prefix string) {
		for _, child := range n.Children {
			path := child.Name.Local
			if prefix != "" {
				path = prefix + "/" + path
			}
			if len(child.Children) == 0 {
				out[path] = strings.TrimSpace(child.Text)
			} else {
				walk(child, path)
			}
		}
	}
	walk(node, "")
	return out
}

func renderNode(node *xmlNode) string {
	var buffer bytes.Buffer
	encoder := xml.NewEncoder(&buffer)
	encoder.Indent("", "  ")
	var emit func(*xmlNode) error
	emit = func(n *xmlNode) error {
		start := xml.StartElement{Name: n.Name, Attr: n.Attrs}
		if err := encoder.EncodeToken(start); err != nil {
			return err
		}
		if strings.TrimSpace(n.Text) != "" {
			if err := encoder.EncodeToken(xml.CharData([]byte(strings.TrimSpace(n.Text)))); err != nil {
				return err
			}
		}
		for _, child := range n.Children {
			if err := emit(child); err != nil {
				return err
			}
		}
		return encoder.EncodeToken(start.End())
	}
	_ = emit(node)
	_ = encoder.Flush()
	return buffer.String()
}

func hashBytes(value []byte) string { sum := sha256.Sum256(value); return hex.EncodeToString(sum[:]) }
func shortHash(value string) string {
	if len(value) > 10 {
		return value[:10]
	}
	return value
}
func valueOrDefault(value, fallback string) string {
	if strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}
func sanitizeID(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	dash := false
	for _, r := range value {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			dash = false
		} else if !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}
func uniqueCardID(cards []model.Card, base string) string {
	used := map[string]bool{}
	for _, card := range cards {
		used[card.ID] = true
	}
	if !used[base] {
		return base
	}
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s-%d", base, i)
		if !used[candidate] {
			return candidate
		}
	}
}
func joinPath(base, child string) string {
	base = strings.Trim(strings.TrimSpace(base), "/")
	child = strings.Trim(strings.TrimSpace(child), "/")
	if base == "" || base == "." {
		return child
	}
	if child == "" || child == "." {
		return base
	}
	return base + "/" + child
}
