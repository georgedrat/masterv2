package intent

import (
	"fmt"
	"sort"
	"strings"

	"vector2/internal/model"
)

type CardSelection struct {
	Cards     []model.Card `json:"cards"`
	Text      string       `json:"text"`
	StartLine int          `json:"start_line"`
	EndLine   int          `json:"end_line"`
}

func SelectContiguousCards(text string, cardIDs []string) (CardSelection, error) {
	doc, valid := Parse(text)
	if !valid {
		return CardSelection{}, fmt.Errorf("raw intent must be valid before extracting cards")
	}
	if len(cardIDs) == 0 {
		return CardSelection{}, fmt.Errorf("select at least one card")
	}
	wanted := map[string]bool{}
	for _, id := range cardIDs {
		wanted[id] = true
	}
	indices := []int{}
	cards := []model.Card{}
	for i, c := range doc.Cards {
		if wanted[c.ID] {
			if c.Type == "test_definition" {
				return CardSelection{}, fmt.Errorf("the Test Definition Card cannot be extracted")
			}
			indices = append(indices, i)
			cards = append(cards, c)
		}
	}
	if len(cards) != len(wanted) {
		return CardSelection{}, fmt.Errorf("one or more selected cards were not found")
	}
	sort.Ints(indices)
	for i := 1; i < len(indices); i++ {
		if indices[i] != indices[i-1]+1 {
			return CardSelection{}, fmt.Errorf("selected cards must be contiguous")
		}
	}
	lines := splitLines(text)
	start := cards[0].Range.StartLine
	end := cards[len(cards)-1].Range.EndLine
	return CardSelection{Cards: cards, Text: strings.Join(lines[start-1:end], "\n"), StartLine: start, EndLine: end}, nil
}

func ReplaceCardRange(text string, selection CardSelection, replacement string) string {
	lines := splitLines(text)
	before := append([]string{}, lines[:selection.StartLine-1]...)
	after := append([]string{}, lines[selection.EndLine:]...)
	block := strings.Split(strings.TrimSpace(replacement), "\n")
	out := append(before, block...)
	out = append(out, after...)
	return strings.Join(out, "\n")
}

func InsertCardAfter(text, cardID, block string) (string, error) {
	doc, valid := Parse(text)
	if !valid {
		return text, fmt.Errorf("raw intent must be valid")
	}
	card := doc.FindCard(cardID)
	if card == nil {
		return text, fmt.Errorf("card %q not found", cardID)
	}
	return insertLines(text, card.Range.EndLine+1, strings.Split(strings.TrimSpace(block), "\n")), nil
}

func RenderProcedureDocument(id, name, revision, platform, sourceTestID string, contract model.ProcedureContract, cardsText string) string {
	lines := []string{"vector_intent_version: 0", "", "card " + id + " procedure_definition:", "  name: " + formatScalar("name", name), "  revision: " + formatScalar("revision", revision), "  platform: " + formatScalar("platform", platform), "  source_test: " + formatScalar("source_test", sourceTestID)}
	keys := make([]string, 0, len(contract.Requires))
	for k := range contract.Requires {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		lines = append(lines, "  requires."+k+": "+formatScalar("requires", contract.Requires[k].Value))
	}
	keys = keys[:0]
	for k := range contract.Ensures {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		lines = append(lines, "  ensures."+k+": "+formatScalar("ensures", contract.Ensures[k].Value))
	}
	if len(contract.Preserves) > 0 {
		lines = append(lines, "  preserves: "+formatScalar("preserves", strings.Join(contract.Preserves, ",")))
	}
	if len(contract.MayChange) > 0 {
		lines = append(lines, "  may_change: "+formatScalar("may_change", strings.Join(contract.MayChange, ",")))
	}
	lines = append(lines, "", strings.TrimSpace(cardsText), "")
	return strings.Join(lines, "\n")
}

func RenderCallCard(cardID, name, procedureID, revision, invocationID string) string {
	return strings.Join([]string{"card " + cardID + " call:", "  name: " + formatScalar("name", name), "  procedure: " + formatScalar("procedure", procedureID), "  revision: " + formatScalar("revision", revision), "  invocation: " + formatScalar("invocation", invocationID), ""}, "\n")
}
