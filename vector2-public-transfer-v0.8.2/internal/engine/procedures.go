package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"vector2/internal/intent"
	"vector2/internal/model"
)

type ExtractProcedureRequest struct {
	CardIDs     []string `json:"card_ids"`
	ProcedureID string   `json:"procedure_id"`
	Name        string   `json:"name"`
	Revision    string   `json:"revision"`
	Mode        string   `json:"mode"`
}
type RefactorRecord struct {
	ID             string `json:"id"`
	CreatedAt      string `json:"created_at"`
	OriginalIntent string `json:"original_intent"`
	ProcedurePath  string `json:"procedure_path"`
	ProcedureID    string `json:"procedure_id"`
	CallCardID     string `json:"call_card_id,omitempty"`
	Mode           string `json:"mode"`
}

func (w *Workspace) loadProceduresLocked() error {
	w.procedures = map[string]model.ProcedureDefinition{}
	entries, err := os.ReadDir(w.procedureDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".v2p") {
			continue
		}
		path := filepath.Join(w.procedureDir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		doc, valid := intent.Parse(string(data))
		if !valid {
			return fmt.Errorf("procedure %s is unparseable", e.Name())
		}
		proc, err := procedureFromDocument(doc, path, data)
		if err != nil {
			return err
		}
		if _, exists := w.procedures[proc.ID]; exists {
			return fmt.Errorf("duplicate procedure id %q", proc.ID)
		}
		w.procedures[proc.ID] = proc
	}
	return nil
}
func (w *Workspace) loadLastRefactorLocked() error {
	path := filepath.Join(w.refactorDir, "last-extraction.json")
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var r RefactorRecord
	if err := json.Unmarshal(data, &r); err != nil {
		return err
	}
	if r.OriginalIntent != "" && r.ProcedurePath != "" {
		w.lastRefactor = &r
	}
	return nil
}
func procedureFromDocument(doc *model.TestDocument, path string, data []byte) (model.ProcedureDefinition, error) {
	if doc == nil || len(doc.Cards) == 0 || doc.Cards[0].Type != "procedure_definition" {
		return model.ProcedureDefinition{}, fmt.Errorf("procedure document %s must begin with procedure_definition", path)
	}
	root := doc.Cards[0]
	rev := root.Fields["revision"]
	if rev == "" {
		return model.ProcedureDefinition{}, fmt.Errorf("procedure %s missing revision", root.ID)
	}
	c := model.ProcedureContract{Requires: map[string]model.StateValue{}, Ensures: map[string]model.StateValue{}}
	for k, v := range root.Fields {
		if strings.HasPrefix(k, "requires.") {
			d := strings.TrimPrefix(k, "requires.")
			c.Requires[d] = model.StateValue{Value: v, Knowledge: "required", Source: root.ID}
		}
		if strings.HasPrefix(k, "ensures.") {
			d := strings.TrimPrefix(k, "ensures.")
			c.Ensures[d] = model.StateValue{Value: v, Knowledge: "guaranteed", Source: root.ID}
		}
	}
	c.Preserves = splitCSV(root.Fields["preserves"])
	c.MayChange = splitCSV(root.Fields["may_change"])
	sum := sha256.Sum256(data)
	return model.ProcedureDefinition{ID: root.ID, Name: root.Name, Revision: rev, Platform: root.Fields["platform"], Path: path, Hash: hex.EncodeToString(sum[:]), Contract: c, Document: doc}, nil
}
func splitCSV(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	out := []string{}
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

func (w *Workspace) ExtractProcedure(req ExtractProcedureRequest) (WorkspaceView, model.ProcedureDefinition, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.parseValid || w.lastValidDoc == nil {
		return w.viewLocked(), model.ProcedureDefinition{}, fmt.Errorf("raw intent must be valid before extracting")
	}
	sel, err := intent.SelectContiguousCards(w.text, req.CardIDs)
	if err != nil {
		return w.viewLocked(), model.ProcedureDefinition{}, err
	}
	id := sanitizeSemanticID(req.ProcedureID, "procedure")
	if id == "" {
		return w.viewLocked(), model.ProcedureDefinition{}, fmt.Errorf("procedure_id is required")
	}
	if _, ok := w.procedures[id]; ok {
		return w.viewLocked(), model.ProcedureDefinition{}, fmt.Errorf("procedure %q already exists", id)
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "Extracted Procedure"
	}
	rev := strings.TrimSpace(req.Revision)
	if rev == "" {
		rev = "1.0.0"
	}
	mode := req.Mode
	if mode == "" {
		mode = "replace_with_call"
	}
	if mode != "replace_with_call" && mode != "copy_pattern" {
		return w.viewLocked(), model.ProcedureDefinition{}, fmt.Errorf("invalid extraction mode")
	}
	contract, err := w.deriveContractLocked(sel.Cards)
	if err != nil {
		return w.viewLocked(), model.ProcedureDefinition{}, err
	}
	td := w.lastValidDoc.TestDefinition()
	procText := intent.RenderProcedureDocument(id, name, rev, td.Fields["platform"], td.ID, contract, sel.Text)
	path := filepath.Join(w.procedureDir, id+"@"+rev+".v2p")
	if err := os.WriteFile(path, []byte(procText), 0644); err != nil {
		return w.viewLocked(), model.ProcedureDefinition{}, err
	}
	parsed, valid := intent.Parse(procText)
	if !valid {
		_ = os.Remove(path)
		return w.viewLocked(), model.ProcedureDefinition{}, fmt.Errorf("generated procedure did not parse")
	}
	proc, err := procedureFromDocument(parsed, path, []byte(procText))
	if err != nil {
		return w.viewLocked(), model.ProcedureDefinition{}, err
	}
	original := w.text
	callID := ""
	if mode == "replace_with_call" {
		callID = nextCardID(w.lastValidDoc, "call-"+id)
		inv := "inv-" + strings.TrimPrefix(callID, "card-")
		w.text = intent.ReplaceCardRange(w.text, sel, intent.RenderCallCard(callID, name, id, rev, inv))
		if err := os.WriteFile(w.intentPath, []byte(w.text), 0644); err != nil {
			return w.viewLocked(), model.ProcedureDefinition{}, err
		}
	}
	w.procedures[id] = proc
	r := RefactorRecord{ID: "refactor-" + time.Now().UTC().Format("20060102T150405.000000000Z"), CreatedAt: time.Now().UTC().Format(time.RFC3339Nano), OriginalIntent: original, ProcedurePath: path, ProcedureID: id, CallCardID: callID, Mode: mode}
	w.lastRefactor = &r
	_ = w.persistRefactorLocked(r)
	w.refreshLocked()
	return w.viewLocked(), proc, nil
}
func (w *Workspace) DuplicateCall(callID string) (WorkspaceView, string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.parseValid || w.lastValidDoc == nil {
		return w.viewLocked(), "", fmt.Errorf("raw intent must be valid")
	}
	card := w.lastValidDoc.FindCard(callID)
	if card == nil || card.Type != "call" {
		return w.viewLocked(), "", fmt.Errorf("call card %q not found", callID)
	}
	newID := nextCardID(w.lastValidDoc, "call-"+card.Fields["procedure"])
	block := intent.RenderCallCard(newID, card.Name, card.Fields["procedure"], card.Fields["revision"], "inv-"+strings.TrimPrefix(newID, "card-"))
	updated, err := intent.InsertCardAfter(w.text, callID, block)
	if err != nil {
		return w.viewLocked(), "", err
	}
	w.text = updated
	if err := os.WriteFile(w.intentPath, []byte(updated), 0644); err != nil {
		return w.viewLocked(), "", err
	}
	w.refreshLocked()
	return w.viewLocked(), newID, nil
}
func (w *Workspace) UndoLastRefactor() (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.lastRefactor == nil {
		return w.viewLocked(), fmt.Errorf("no extraction refactor is available to undo")
	}
	r := *w.lastRefactor
	w.text = r.OriginalIntent
	if err := os.WriteFile(w.intentPath, []byte(w.text), 0644); err != nil {
		return w.viewLocked(), err
	}
	_ = os.Remove(r.ProcedurePath)
	delete(w.procedures, r.ProcedureID)
	w.lastRefactor = nil
	_ = os.Remove(filepath.Join(w.refactorDir, "last-extraction.json"))
	w.refreshLocked()
	return w.viewLocked(), nil
}

func (w *Workspace) deriveContractLocked(cards []model.Card) (model.ProcedureContract, error) {
	if len(cards) == 0 {
		return model.ProcedureContract{}, fmt.Errorf("no cards selected")
	}
	first := findCardState(w.analysis.CardStates, cards[0].ID)
	last := findCardState(w.analysis.CardStates, cards[len(cards)-1].ID)
	if first == nil || last == nil {
		return model.ProcedureContract{}, fmt.Errorf("selected state unavailable")
	}
	c := model.ProcedureContract{Requires: map[string]model.StateValue{}, Ensures: map[string]model.StateValue{}}
	selected := map[string]bool{}
	touched := map[string]bool{}
	produced := map[string]bool{}
	for _, card := range cards {
		selected[card.ID] = true
	}
	for _, op := range w.analysis.Operations {
		if !selected[op.CardID] {
			continue
		}
		if op.Kind == "display_control" {
			d := op.Fields["display"]
			if !produced[d] {
				c.Requires[d] = model.StateValue{Value: op.Fields["screen"], Knowledge: "required", Source: cards[0].ID}
			}
			touched[d] = true
			produced[d] = true
			for display, after := range last.After.Displays {
				before := first.Before.Displays[display]
				if after.Value != before.Value {
					touched[display] = true
				}
			}
		}
	}
	ids := []string{}
	for _, d := range w.analysis.Platform.Displays {
		ids = append(ids, d.ID)
	}
	sort.Strings(ids)
	for _, d := range ids {
		final := last.After.Displays[d]
		if touched[d] {
			if final.Value == "" || final.Value == "unknown" {
				c.MayChange = append(c.MayChange, d)
			} else {
				c.Ensures[d] = model.StateValue{Value: final.Value, Knowledge: "guaranteed", Source: cards[len(cards)-1].ID}
			}
		} else {
			c.Preserves = append(c.Preserves, d)
		}
	}
	return c, nil
}
func findCardState(states []model.CardState, id string) *model.CardState {
	for i := range states {
		if states[i].CardID == id {
			return &states[i]
		}
	}
	return nil
}
func nextCardID(doc *model.TestDocument, base string) string {
	base = sanitizeSemanticID(base, "card")
	used := map[string]bool{}
	for _, c := range doc.Cards {
		used[c.ID] = true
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
func sanitizeSemanticID(v, prefix string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	var b strings.Builder
	dash := false
	for _, r := range v {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if ok {
			b.WriteRune(r)
			dash = false
		} else if !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	v = strings.Trim(b.String(), "-")
	if v == "" {
		return ""
	}
	if !strings.HasPrefix(v, prefix+"-") && v != prefix {
		v = prefix + "-" + v
	}
	return v
}
func (w *Workspace) persistRefactorLocked(r RefactorRecord) error {
	data, _ := json.MarshalIndent(r, "", "  ")
	return os.WriteFile(filepath.Join(w.refactorDir, "last-extraction.json"), data, 0644)
}
func sortedProcedures(m map[string]model.ProcedureDefinition) []model.ProcedureDefinition {
	out := make([]model.ProcedureDefinition, 0, len(m))
	for _, p := range m {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
