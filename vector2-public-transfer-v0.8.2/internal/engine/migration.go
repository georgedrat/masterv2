package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"vector2/internal/importer"
	"vector2/internal/intent"
	"vector2/internal/model"
)

type ImportLegacyRequest struct {
	AdapterID string `json:"adapter_id"`
	Filename  string `json:"filename"`
}

type BuildMigrationCandidateRequest struct {
	CardIDs []string `json:"card_ids"`
	Name    string   `json:"name"`
}

type PromoteMigrationRequest struct {
	CandidateID string                     `json:"candidate_id"`
	Name        string                     `json:"name"`
	Operations  []model.CandidateOperation `json:"operations"`
}

type MigrationPromotionRefactor struct {
	ID             string `json:"id"`
	OriginalIntent string `json:"original_intent"`
	PromotionID    string `json:"promotion_id"`
	PromotedCardID string `json:"promoted_card_id"`
	CreatedAt      string `json:"created_at"`
}

type activeAdapterState struct {
	AdapterID string `json:"adapter_id"`
}

func (w *Workspace) loadActiveAdapterLocked() error {
	data, err := os.ReadFile(w.activeAdapterPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var state activeAdapterState
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}
	if state.AdapterID != "" {
		if _, ok := w.registry.Adapters[state.AdapterID]; !ok {
			return fmt.Errorf("persisted adapter %s is unavailable", state.AdapterID)
		}
		w.adapterID = state.AdapterID
	}
	return nil
}

func (w *Workspace) persistActiveAdapterLocked() error {
	data, _ := json.MarshalIndent(activeAdapterState{AdapterID: w.adapterID}, "", "  ")
	return os.WriteFile(w.activeAdapterPath, data, 0644)
}

func (w *Workspace) loadMigrationLocked() error {
	activePath := filepath.Join(w.migrationDir, "active-migration.json")
	data, err := os.ReadFile(activePath)
	if err == nil {
		var record model.MigrationRecord
		if err := json.Unmarshal(data, &record); err != nil {
			return err
		}
		w.migration = &record
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	candidateData, err := os.ReadFile(filepath.Join(w.migrationDir, "candidate.json"))
	if err == nil {
		var candidate model.MigrationCandidate
		if err := json.Unmarshal(candidateData, &candidate); err != nil {
			return err
		}
		w.migrationCandidate = &candidate
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	promotionData, err := os.ReadFile(filepath.Join(w.migrationDir, "last-promotion.json"))
	if err == nil {
		var refactor MigrationPromotionRefactor
		if err := json.Unmarshal(promotionData, &refactor); err != nil {
			return err
		}
		w.lastPromotion = &refactor
	}
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (w *Workspace) persistMigrationLocked() error {
	if w.migration == nil {
		return nil
	}
	data, _ := json.MarshalIndent(w.migration, "", "  ")
	return os.WriteFile(filepath.Join(w.migrationDir, "active-migration.json"), data, 0644)
}

func (w *Workspace) ImportLegacy(req ImportLegacyRequest) (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	adapter, ok := w.registry.Adapters[req.AdapterID]
	if !ok {
		return w.viewLocked(), fmt.Errorf("import adapter %q is unavailable", req.AdapterID)
	}
	if adapter.Import.Format == "" {
		return w.viewLocked(), fmt.Errorf("adapter %s does not provide import mappings", req.AdapterID)
	}
	filename := filepath.Base(strings.TrimSpace(req.Filename))
	if filename == "" || filename != strings.TrimSpace(req.Filename) {
		return w.viewLocked(), fmt.Errorf("filename must identify one file in the legacy inbox")
	}
	sourcePath := filepath.Join(w.legacyInboxDir, filename)
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		return w.viewLocked(), err
	}

	migrationID := "migration-" + time.Now().UTC().Format("20060102T150405.000000000Z")
	dir := filepath.Join(w.migrationDir, migrationID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return w.viewLocked(), err
	}
	snapshotPath := filepath.Join(dir, "source.xml")
	if err := os.WriteFile(snapshotPath, source, 0444); err != nil {
		return w.viewLocked(), err
	}
	originalIntentPath := filepath.Join(dir, "pre-import-intent.v2i")
	if err := os.WriteFile(originalIntentPath, []byte(w.text), 0644); err != nil {
		return w.viewLocked(), err
	}
	result, err := importer.ImportXML(source, filename, sourcePath, snapshotPath, migrationID, adapter)
	if err != nil {
		return w.viewLocked(), err
	}
	importedPath := filepath.Join(dir, "imported-intent.v2i")
	if err := os.WriteFile(importedPath, []byte(result.IntentText), 0644); err != nil {
		return w.viewLocked(), err
	}
	result.Record.OriginalIntentPath = originalIntentPath
	result.Record.ImportedIntentPath = importedPath

	w.text = result.IntentText
	if err := os.WriteFile(w.intentPath, []byte(w.text), 0644); err != nil {
		return w.viewLocked(), err
	}
	w.adapterID = req.AdapterID
	if err := w.persistActiveAdapterLocked(); err != nil {
		return w.viewLocked(), err
	}
	w.migration = &result.Record
	w.migrationCandidate = nil
	w.lastPromotion = nil
	_ = os.Remove(filepath.Join(w.migrationDir, "candidate.json"))
	_ = os.Remove(filepath.Join(w.migrationDir, "last-promotion.json"))
	if err := w.persistMigrationLocked(); err != nil {
		return w.viewLocked(), err
	}
	w.refreshLocked()
	return w.viewLocked(), nil
}

func (w *Workspace) BuildMigrationCandidate(req BuildMigrationCandidateRequest) (WorkspaceView, model.MigrationCandidate, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.migration == nil || w.lastValidDoc == nil {
		return w.viewLocked(), model.MigrationCandidate{}, fmt.Errorf("no imported migration is active")
	}
	selection, err := intent.SelectContiguousCards(w.text, req.CardIDs)
	if err != nil {
		return w.viewLocked(), model.MigrationCandidate{}, err
	}
	candidate := model.MigrationCandidate{
		ID:   "candidate-" + time.Now().UTC().Format("20060102T150405.000000000Z"),
		Name: strings.TrimSpace(req.Name), CardType: "display_interaction", Confidence: "human_confirmation_required",
	}
	for _, selectedCard := range selection.Cards {
		candidate.SourceCardIDs = append(candidate.SourceCardIDs, selectedCard.ID)
	}
	if candidate.Name == "" {
		candidate.Name = candidateName(selection.Cards)
	}
	stepByCard := map[string]model.ImportedStepRecord{}
	for _, step := range w.migration.Steps {
		stepByCard[step.CardID] = step
	}
	for _, card := range selection.Cards {
		if card.Type != "imported_atomic" && card.Type != "imported_composite" {
			return w.viewLocked(), model.MigrationCandidate{}, fmt.Errorf("card %s is not imported atomic material", card.ID)
		}
		if step, ok := stepByCard[card.ID]; ok {
			candidate.OriginalXML += step.RawFragment + "\n"
		}
		for _, operation := range card.Operations {
			fields := copyFields(operation.Fields)
			delete(fields, "derived_from")
			candidate.Operations = append(candidate.Operations, model.CandidateOperation{
				ID: intent.CandidateOperationID("op-promoted", len(candidate.Operations)), Kind: operation.Kind, Role: operation.Role,
				Fields: fields, DerivedFrom: card.ID + "/" + operation.ID,
			})
		}
	}
	if !candidateHasPrimary(candidate) {
		candidate.Diagnostics = append(candidate.Diagnostics, model.Diagnostic{Stage: "migration", Severity: "warning", Message: "candidate has no primary display action; confirm or modify before promotion", EntityID: candidate.ID})
	}
	w.migrationCandidate = &candidate
	data, _ := json.MarshalIndent(candidate, "", "  ")
	_ = os.WriteFile(filepath.Join(w.migrationDir, "candidate.json"), data, 0644)
	return w.viewLocked(), candidate, nil
}

func (w *Workspace) PromoteMigrationCandidate(req PromoteMigrationRequest) (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.migration == nil || w.migrationCandidate == nil {
		return w.viewLocked(), fmt.Errorf("no migration candidate is awaiting confirmation")
	}
	if req.CandidateID != w.migrationCandidate.ID {
		return w.viewLocked(), fmt.Errorf("candidate changed; rebuild the candidate before promotion")
	}
	candidate := *w.migrationCandidate
	if strings.TrimSpace(req.Name) != "" {
		candidate.Name = strings.TrimSpace(req.Name)
	}
	if len(req.Operations) > 0 {
		candidate.Operations = req.Operations
	}
	if !candidateHasPrimary(candidate) {
		return w.viewLocked(), fmt.Errorf("native display interaction requires a confirmed primary display action")
	}
	cardID := nextCardID(w.lastValidDoc, "card-promoted-"+sanitizeSemanticID(candidate.Name, "interaction"))
	for index := range candidate.Operations {
		candidate.Operations[index].ID = intent.CandidateOperationID("op-"+strings.TrimPrefix(cardID, "card-"), index)
	}
	promotedText := intent.RenderPromotedCard(cardID, candidate.Name, w.migration.ID, candidate.SourceCardIDs, candidate.Operations)
	original := w.text
	updated, _, err := intent.ReplaceCardsWithPromotion(w.text, candidate.SourceCardIDs, promotedText)
	if err != nil {
		return w.viewLocked(), err
	}
	w.text = updated
	if err := os.WriteFile(w.intentPath, []byte(updated), 0644); err != nil {
		return w.viewLocked(), err
	}
	promotionID := "promotion-" + time.Now().UTC().Format("20060102T150405.000000000Z")
	opSources := map[string]string{}
	for _, operation := range candidate.Operations {
		opSources[operation.ID] = operation.DerivedFrom
	}
	promotion := model.PromotionRecord{ID: promotionID, PromotedAt: time.Now().UTC().Format(time.RFC3339Nano), PromotedCardID: cardID, SourceCardIDs: candidate.SourceCardIDs, OperationSources: opSources, OriginalXML: candidate.OriginalXML, Status: "human_confirmed"}
	w.migration.Promotions = append(w.migration.Promotions, promotion)
	w.lastPromotion = &MigrationPromotionRefactor{ID: "refactor-" + promotionID, OriginalIntent: original, PromotionID: promotionID, PromotedCardID: cardID, CreatedAt: time.Now().UTC().Format(time.RFC3339Nano)}
	refactorData, _ := json.MarshalIndent(w.lastPromotion, "", "  ")
	_ = os.WriteFile(filepath.Join(w.migrationDir, "last-promotion.json"), refactorData, 0644)
	w.migrationCandidate = nil
	_ = os.Remove(filepath.Join(w.migrationDir, "candidate.json"))
	w.refreshLocked()
	if view, ok := w.compilation.CardViews[cardID]; ok {
		w.migration.Promotions[len(w.migration.Promotions)-1].RegeneratedXML = view.LocalXML
	}
	_ = w.persistMigrationLocked()
	return w.viewLocked(), nil
}

func (w *Workspace) UndoMigrationPromotion() (WorkspaceView, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.lastPromotion == nil || w.migration == nil {
		return w.viewLocked(), fmt.Errorf("no migration promotion is available to undo")
	}
	w.text = w.lastPromotion.OriginalIntent
	if err := os.WriteFile(w.intentPath, []byte(w.text), 0644); err != nil {
		return w.viewLocked(), err
	}
	promotionID := w.lastPromotion.PromotionID
	filtered := w.migration.Promotions[:0]
	for _, promotion := range w.migration.Promotions {
		if promotion.ID != promotionID {
			filtered = append(filtered, promotion)
		}
	}
	w.migration.Promotions = filtered
	w.lastPromotion = nil
	_ = os.Remove(filepath.Join(w.migrationDir, "last-promotion.json"))
	_ = w.persistMigrationLocked()
	w.refreshLocked()
	return w.viewLocked(), nil
}

func (w *Workspace) migrationViewLocked() model.MigrationWorkspaceView {
	view := model.MigrationWorkspaceView{Active: w.migration != nil, Candidate: w.migrationCandidate, CanUndoPromotion: w.lastPromotion != nil, ActiveAdapterID: w.adapterID}
	if w.migration == nil {
		return view
	}
	copyRecord := *w.migration
	copyRecord.Steps = append([]model.ImportedStepRecord(nil), w.migration.Steps...)
	copyRecord.Promotions = append([]model.PromotionRecord(nil), w.migration.Promotions...)
	view.Record = &copyRecord
	for _, promotion := range w.migration.Promotions {
		regenerated := promotion.RegeneratedXML
		if cardView, ok := w.compilation.CardViews[promotion.PromotedCardID]; ok {
			regenerated = cardView.LocalXML
		}
		view.Comparisons = append(view.Comparisons, model.MigrationComparison{PromotionID: promotion.ID, PromotedCardID: promotion.PromotedCardID, OriginalXML: promotion.OriginalXML, RegeneratedXML: regenerated, SemanticStatus: promotion.Status})
	}
	return view
}

func candidateHasPrimary(candidate model.MigrationCandidate) bool {
	for _, operation := range candidate.Operations {
		if operation.Kind == "display_control" && operation.Role == "primary_action" {
			return true
		}
	}
	return false
}

func candidateName(cards []model.Card) string {
	for _, card := range cards {
		for _, operation := range card.Operations {
			if operation.Kind == "annotation" && strings.TrimSpace(operation.Fields["content"]) != "" {
				text := strings.TrimSpace(operation.Fields["content"])
				if index := strings.Index(text, "."); index > 0 {
					text = text[:index]
				}
				if len(text) > 60 {
					text = text[:60]
				}
				return text
			}
		}
	}
	return "Promoted Legacy Interaction"
}

func sortedStepCards(record *model.MigrationRecord) []string {
	if record == nil {
		return nil
	}
	steps := append([]model.ImportedStepRecord(nil), record.Steps...)
	sort.Slice(steps, func(i, j int) bool { return steps[i].Order < steps[j].Order })
	out := make([]string, 0, len(steps))
	for _, step := range steps {
		out = append(out, step.CardID)
	}
	return out
}
