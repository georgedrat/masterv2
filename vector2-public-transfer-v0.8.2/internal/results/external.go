package results

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"vector2/internal/config"
	"vector2/internal/model"
)

type xmlNode struct {
	Name     string
	Text     string
	Children []*xmlNode
}

func ScanExternalArtifacts(workspaceDir string, profile config.ResultDiscoveryProfile, adapter config.Adapter) ([]model.ExternalArtifactReport, error) {
	format, ok := adapter.ExternalResults[profile.ResultFormat]
	if !ok {
		return nil, fmt.Errorf("adapter %s has no external result format %s", adapter.ID, profile.ResultFormat)
	}
	paths := []string{}
	for _, root := range profile.Roots {
		base := filepath.Join(workspaceDir, filepath.FromSlash(root))
		_ = filepath.WalkDir(base, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if entry.IsDir() {
				if path != base && !profile.Recursive {
					return filepath.SkipDir
				}
				return nil
			}
			for _, pattern := range profile.Patterns {
				if matched, _ := filepath.Match(pattern, entry.Name()); matched {
					paths = append(paths, path)
					break
				}
			}
			return nil
		})
	}
	sort.Strings(paths)
	reports := make([]model.ExternalArtifactReport, 0, len(paths))
	for _, path := range paths {
		report, err := parseExternalXML(path, profile, adapter, format)
		if err != nil {
			data, _ := os.ReadFile(path)
			info, _ := os.Stat(path)
			reports = append(reports, model.ExternalArtifactReport{ReportID: "external-" + shortHash(data), SourceType: "external_trf", ReportLevel: "physical_only", SemanticTraceAvailable: false, DiscoveryProfileID: profile.ID, AdapterID: adapter.ID, ResultFormat: profile.ResultFormat, Path: path, Filename: filepath.Base(path), Hash: hashBytes(data), ModifiedAt: formatTime(info), DiscoveredAt: time.Now().UTC().Format(time.RFC3339), RawEvidence: string(data), Status: "ERROR", Diagnostics: []model.Diagnostic{{Stage: "result_discovery", Severity: "error", Message: err.Error()}}})
			continue
		}
		reports = append(reports, report)
	}
	return reports, nil
}

func parseExternalXML(path string, profile config.ResultDiscoveryProfile, adapter config.Adapter, format config.ExternalResultFormat) (model.ExternalArtifactReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.ExternalArtifactReport{}, err
	}
	root, err := parseXML(data)
	if err != nil {
		return model.ExternalArtifactReport{}, fmt.Errorf("parse %s: %w", filepath.Base(path), err)
	}
	if root.Name != format.RootTag {
		return model.ExternalArtifactReport{}, fmt.Errorf("root tag %s does not match configured %s", root.Name, format.RootTag)
	}
	info, _ := os.Stat(path)
	rawStatus := nodeValue(root, format.SummaryFields["status"])
	report := model.ExternalArtifactReport{
		ReportID: "external-" + shortHash(data), SourceType: "external_trf", ReportLevel: "physical_only", SemanticTraceAvailable: false,
		DiscoveryProfileID: profile.ID, AdapterID: adapter.ID, ResultFormat: profile.ResultFormat, Path: path, Filename: filepath.Base(path), Hash: hashBytes(data), ModifiedAt: formatTime(info), DiscoveredAt: time.Now().UTC().Format(time.RFC3339),
		ExternalRunID: nodeValue(root, format.SummaryFields["run_id"]), TestName: nodeValue(root, format.SummaryFields["test_name"]), RawStatus: rawStatus, Status: normalizeStatus(rawStatus, format.StatusMap), StartedAt: nodeValue(root, format.SummaryFields["started_at"]), DurationMS: parseInt(nodeValue(root, format.SummaryFields["duration_ms"])), Message: nodeValue(root, format.SummaryFields["message"]), RawEvidence: string(data),
	}
	for _, step := range nodeList(root, format.StepCollection) {
		stepStatus := nodeValue(step, format.StepFields["status"])
		report.Physical = append(report.Physical, model.PhysicalResult{GeneratedID: nodeValue(step, format.StepFields["id"]), RawStatus: stepStatus, Status: normalizeStatus(stepStatus, format.StatusMap), DurationMS: parseInt(nodeValue(step, format.StepFields["duration_ms"])), Message: joinNonEmpty(nodeValue(step, format.StepFields["name"]), nodeValue(step, format.StepFields["message"]))})
	}
	return report, nil
}

func parseXML(data []byte) (*xmlNode, error) {
	dec := xml.NewDecoder(strings.NewReader(string(data)))
	var stack []*xmlNode
	var root *xmlNode
	for {
		tok, err := dec.Token()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &xmlNode{Name: t.Name.Local}
			if len(stack) > 0 {
				stack[len(stack)-1].Children = append(stack[len(stack)-1].Children, n)
			} else {
				root = n
			}
			stack = append(stack, n)
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].Text += string(t)
			}
		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if root == nil {
		return nil, fmt.Errorf("empty XML")
	}
	return root, nil
}
func nodeValue(root *xmlNode, path string) string {
	nodes := nodeList(root, path)
	if len(nodes) == 0 {
		return ""
	}
	return strings.TrimSpace(nodes[0].Text)
}
func nodeList(root *xmlNode, path string) []*xmlNode {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	current := []*xmlNode{root}
	if len(parts) > 0 && parts[0] == root.Name {
		parts = parts[1:]
	}
	for _, part := range parts {
		next := []*xmlNode{}
		for _, node := range current {
			for _, child := range node.Children {
				if child.Name == part {
					next = append(next, child)
				}
			}
		}
		current = next
	}
	return current
}
func parseInt(value string) int { n, _ := strconv.Atoi(strings.TrimSpace(value)); return n }
func formatTime(info os.FileInfo) string {
	if info == nil {
		return ""
	}
	return info.ModTime().UTC().Format(time.RFC3339)
}
func shortHash(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:8]) }
func joinNonEmpty(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + ": " + b
}
