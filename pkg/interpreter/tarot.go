package interpreter

import (
	"fmt"
	"math/rand"
	"strings"
)

type drawCard struct {}
type cardDescription struct{ Upright, Reversed string }

func (drawCard) Arity() int { return 1 }

const reversedSuffix = " (reversed)"

var majorArcana = []string{
	"The Fool", "The Magician", "The High Priestess", "The Empress",
	"The Emperor", "The Hierophant", "The Lovers", "The Chariot",
	"Strength", "The Hermit", "Wheel of Fortune", "Justice",
	"The Hanged Man", "Death", "Temperance", "The Devil",
	"The Tower", "The Star", "The Moon", "The Sun",
	"Judgement", "The World",
}

var drawSpreads = map[int][]string{
	2: {"Light", "Shadow"},
	3: {"Past", "Present", "Future"},
	4: {"Fire", "Water", "Air", "Earth"},
	5: {"Present", "Challenge", "Past", "Future", "Outcome"},
	7: {"Past", "Present", "Hidden influences", "Obstacles", "Environment", "Advice", "Outcome"},
	10: {"Present", "Challenge", "Foundation", "Recent past", "Crown", "Near future", "Self", "Environment", "Hopes and fears", "Outcome"},
	12: {"Aries", "Taurus", "Gemini", "Cancer", "Leo", "Virgo", "Libra", "Scorpio", "Sagittarius", "Capricorn", "Aquarius", "Pisces"},
}
var cardDescriptions = map[string]cardDescription{
	"The Fool": {
		Upright: "innocence, new beginnings, free spirit",
		Reversed: "recklessness, taken advantage of, inconsideration",
	},
	"The Magician": {
		Upright: "willpower, desire, creation, manifestation",
		Reversed: "trickery, illusion, out of touch",
	},
	"The High Priestess": {
		Upright: "intuition, unconscious, inner voice",
		Reversed: "lack of center, lost inner voice, repressed feelings",
	},
	"The Empress":        {
		Upright: "motherhood, fertility, nature",
		Reversed: "dependence, smothering, emptiness, nosiness",
	},
	"The Emperor":        {
		Upright: "authority, structure, control",
		Reversed: "tyranny, rigidity, coldness",
	},
	"The Hierophant":     {
		Upright: "tradition, conformity, morality",
		Reversed: "rebellion, subversiveness, new approaches",
	},
	"The Lovers":         {
		Upright: "partnership, duality, union",
		Reversed: "disharmony, one-sidedness, imbalance",
	},
	"The Chariot":        {
		Upright: "direction, control, willpower",
		Reversed: "lack of direction, lack of control, aggression",
	},
	"Strength":           {
		Upright: "bravery, compassion, focus, inner strength",
		Reversed: "self-doubt, weakness, insecurity",
	},
	"The Hermit":         {
		Upright: "contemplation, search for truth, inner guidance",
		Reversed: "isolation, loneliness, lost your way",
	},
	"Wheel of Fortune":   {
		Upright: "change, cycles, inevitable",
		Reversed: "no control, bad luck, resisting change",
	},
	"Justice":            {
		Upright: "cause and effect, clarity, truth, accountability",
		Reversed: "unfairness, dishonesty, unaccountability",
	},
	"The Hanged Man":     {
		Upright: "sacrifice, release, martyrdom",
		Reversed: "stalling, indecision, needless sacrifice",
	},
	"Death":              {
		Upright: "end of cycle, endings, transformation",
		Reversed: "resisting change, stagnation, decay",
	},
	"Temperance":         {
		Upright: "balance, moderation, patience",
		Reversed: "excess, imbalance",
	},
	"The Devil":          {
		Upright: "attachment, temptation, addiction",
		Reversed: "breaking free, reclaiming power",
	},
	"The Tower":          {
		Upright: "sudden upheaval, revelation",
		Reversed: "avoiding disaster, fear of change",
	},
	"The Star":           {
		Upright: "hope, renewal, calm",
		Reversed: "despair, discouragement",
	},
	"The Sun":            {
		Upright: "joy, success, vitality",
		Reversed: "temporary sadness, dimmed optimism",
	},
	"Judgement":          {
		Upright: "reflection, reckoning, awakening",
		Reversed: "self-doubt, ignoring the call",
	},
	"The World":          {
		Upright: "completion, wholeness, achievement",
		Reversed: "incompletion, loose ends",
	},
}

func (drawCard) Call(in *Interpreter, args []any) any {
	var n int

	switch v := args[0].(type) {
	case int:
		n = v
	case int64:
		n = int(v)
	default:
		panic("draw: n must be a grain")
	}

	if n < 1 || n > len(majorArcana) {
		panic(fmt.Sprintf("draw: n must be between 1 and %d", len(majorArcana)))
	}

	// copy of deck is the one being shuffled, original deck is preserved
	deck := append([]string(nil), majorArcana...)
	rand.Shuffle(len(deck), func(a, b int) { deck[a], deck[b] = deck[b], deck[a] })

	positions := drawSpreads[n]

	cards := make([]string, n)
	for k := 0; k < n; k++ {
		card := deck[k]
		if rand.Intn(2) == 1 {	// determines if reversed or not
			card += reversedSuffix
		}
		if positions != nil {	// only for specific spreads
			card = positions[k] + ": " + card
		}
		cards[k] = card
	}
	return strings.Join(cards, "\n")
}

func scryCard(in *Interpreter, args []any) any {
	name, ok := args[0].(string)

	if !ok {
		panic("scry: card must be a scroll")
	}

	d, found := cardDescriptions[strings.TrimSpace(name)]
	if !found {
		panic("scry: unknown card '" + name + "'")
	}

	return name + "\nUpright: " + d.Upright + "\nReversed: " + d.Reversed
}