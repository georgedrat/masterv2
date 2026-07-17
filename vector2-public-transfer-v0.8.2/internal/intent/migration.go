package intent

import (
	"fmt"
	"sort"
	"strings"

	"vector2/internal/config"
	"vector2/internal/model"
)

// RenderImportedTest creates canonical Vector intent for a faithful imported timeline.
func RenderImportedTest(testID, name, platform string, initial []config.ImportInitialState, migrationID string, cards []model.Card) string {
	lines := []string{
		"vector_intent_version: 0",
		"",
		"card card-test-definition test_definition:",
		"  name: " + formatScalar("name", name),
		"  platform: " + formatScalar("platform", platform),
		"  purpose: \"\"\"",
		"  Imported legacy procedure. Physical fidelity and semantic maturity are tracked separately.",
		"  \"\"\"",
		"  migration_record: " + formatScalar("migration_record", migrationID),
		"  imported_test_id: " + formatScalar("imported_test_id", testID),
	}
	for _, state := range initial {
		lines = append(lines,
			"  initial_state "+state.DisplayID+":",
			"    screen: "+formatScalar("screen", state.Screen),
			"    knowledge: "+formatScalar("knowledge", state.Knowledge),
		)
	}
	for _, card := range cards {
		lines = append(lines, "", renderCard(card))
	}
	return strings.Join(lines, "\n") + "\n"
}

func RenderPromotedCard(cardID, name, migrationID string, sourceCardIDs []string, operations []model.CandidateOperation) string {
	lines := []string{
		"card " + cardID + " display_interaction:",
		"  name: " + formatScalar("name", name),
		"  migration.status: \"promoted_semantic\"",
		"  migration.record: " + formatScalar("migration.record", migrationID),
		"  migration.derived_from: " + formatScalar("migration.derived_from", strings.Join(sourceCardIDs, ",")),
	}
	for _, operation := range operations {
		lines = append(lines, "  operation "+operation.ID+" "+operation.Kind+":")
		lines = append(lines, "    role: "+formatScalar("role", operation.Role))
		keys := make([]string, 0, len(operation.Fields))
		for key := range operation.Fields {
			if key != "role" && key != "derived_from" {
				keys = append(keys, key)
			}
		}
		sort.Strings(keys)
		for _, key := range keys {
			lines = append(lines, "    "+key+": "+formatScalar(key, operation.Fields[key]))
		}
		lines = append(lines, "    derived_from: "+formatScalar("derived_from", operation.DerivedFrom))
	}
	return strings.Join(lines, "\n") + "\n"
}

func renderCard(card model.Card) string {
	lines := []string{"card " + card.ID + " " + card.Type + ":", "  name: " + formatScalar("name", card.Name)}
	keys := make([]string, 0, len(card.Fields))
	for key := range card.Fields {
		if key != "name" {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	for _, key := range keys {
		lines = append(lines, "  "+key+": "+formatScalar(key, card.Fields[key]))
	}
	for _, operation := range card.Operations {
		lines = append(lines, "  operation "+operation.ID+" "+operation.Kind+":")
		lines = append(lines, "    role: "+formatScalar("role", operation.Role))
		opKeys := make([]string, 0, len(operation.Fields))
		for key := range operation.Fields {
			if key != "role" {
				opKeys = append(opKeys, key)
			}
		}
		sort.Strings(opKeys)
		for _, key := range opKeys {
			lines = append(lines, "    "+key+": "+formatScalar(key, operation.Fields[key]))
		}
	}
	return strings.Join(lines, "\n")
}

// ReplaceCardsWithPromotion performs the reversible source-level promotion patch.
func ReplaceCardsWithPromotion(text string, cardIDs []string, promoted string) (string, CardSelection, error) {
	selection, err := SelectContiguousCards(text, cardIDs)
	if err != nil {
		return text, CardSelection{}, err
	}
	return ReplaceCardRange(text, selection, promoted), selection, nil
}

func CandidateOperationID(cardID string, index int) string {
	return fmt.Sprintf("%s-op-%02d", cardID, index+1)
}
