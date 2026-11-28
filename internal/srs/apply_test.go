package srs

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const actionsPath = "../../testdata/actions.json"

type fixtureWorld struct {
	words      []int64
	categories []int64
	changes    map[string]Change
}

func (w fixtureWorld) WordExists(id int64) bool       { return slices.Contains(w.words, id) }
func (w fixtureWorld) CategoryReadable(id int64) bool { return slices.Contains(w.categories, id) }
func (w fixtureWorld) Prev(refID string) (Change, bool) {
	ch, ok := w.changes[refID]
	return ch, ok
}

type fixtureRules struct {
	User           string `json:"user"`
	MasteredDays   int    `json:"mastered_days"`
	ReviewBothWays bool   `json:"review_both_ways"`
}

type fixtureCase struct {
	Name       string       `json:"name"`
	Rules      fixtureRules `json:"rules"`
	Words      []int64      `json:"words"`
	Categories []int64      `json:"categories"`
	Cards      []Card       `json:"cards"`
	Study      []Study      `json:"study"`
	Actions    []Action     `json:"actions"`
	Expect     *caseResult  `json:"expect,omitempty"`
}

type caseResult struct {
	Results []string `json:"results"`
	Cards   []Card   `json:"cards"`
	Study   []Study  `json:"study"`
}

func runCase(c fixtureCase) caseResult {
	state := NewState()
	for _, card := range c.Cards {
		state.Cards[CardKey(card.WordID, card.Direction)] = card
	}
	for _, s := range c.Study {
		state.Study[s.CategoryID] = s
	}
	world := fixtureWorld{words: c.Words, categories: c.Categories, changes: map[string]Change{}}
	rules := Rules{User: c.Rules.User, MasteredDays: c.Rules.MasteredDays, ReviewBothWays: c.Rules.ReviewBothWays}
	res := caseResult{Results: []string{}, Cards: []Card{}, Study: []Study{}}
	for _, a := range c.Actions {
		change, ok := Apply(state, a, rules, world)
		if ok {
			world.changes[a.ID] = change
			res.Results = append(res.Results, "applied")
		} else {
			res.Results = append(res.Results, "skipped")
		}
	}
	for _, card := range state.Cards {
		res.Cards = append(res.Cards, card)
	}
	slices.SortFunc(res.Cards, func(a, b Card) int {
		return strings.Compare(CardKey(a.WordID, a.Direction), CardKey(b.WordID, b.Direction))
	})
	for _, s := range state.Study {
		res.Study = append(res.Study, s)
	}
	slices.SortFunc(res.Study, func(a, b Study) int { return int(a.CategoryID - b.CategoryID) })
	return res
}

func generateSchedule() []fixtureCase {
	rng := rand.New(rand.NewPCG(5, 2026))
	res := make([]fixtureCase, 0, 48)
	for i := range 48 {
		rules := fixtureRules{User: []string{"alice", "bob"}[i%2], MasteredDays: []int{30, 60}[i%3%2], ReviewBothWays: i%4 != 3}
		word := int64(100 + i)
		at := fixtureStart + rng.Int64N(200*secondsInDay)
		c := fixtureCase{Name: "chain " + string(rune('A'+i%26)) + string(rune('0'+i/26)), Rules: rules, Words: []int64{word}}
		state := NewState()
		add := func(a Action) {
			a.ID = "a" + string(rune('a'+len(c.Actions)/26)) + string(rune('a'+len(c.Actions)%26))
			c.Actions = append(c.Actions, a)
			Apply(state, a, Rules(rules),
				fixtureWorld{words: c.Words})
		}
		add(Action{Action: ActGot, WordID: new(word), Direction: new(Forward), At: at})
		for range 6 + rng.IntN(12) {
			var due []Card
			for _, card := range state.Cards {
				if card.State == StateReview && card.DueAt != nil {
					due = append(due, card)
				}
			}
			if len(due) == 0 {
				break
			}
			slices.SortFunc(due, func(a, b Card) int { return int(*a.DueAt - *b.DueAt) })
			card := due[0]
			at = max(at+60, *card.DueAt+rng.Int64N(4*secondsInDay)-secondsInDay)
			kind := ActGot
			if rng.Float64() < 0.25 {
				kind = ActMissed
			}
			add(Action{Action: kind, WordID: new(word), Direction: new(card.Direction), At: at})
		}
		res = append(res, c)
	}
	return res
}

type scheduleFixture struct {
	Chains   []fixtureChain `json:"chains"`
	Schedule []fixtureCase  `json:"schedule"`
}

func TestScheduleFixture(t *testing.T) {
	data, err := os.ReadFile(fixturePath)
	require.NoError(t, err)
	var fx scheduleFixture
	require.NoError(t, json.Unmarshal(data, &fx))
	if *update {
		fx.Schedule = generateSchedule()
		for i := range fx.Schedule {
			fx.Schedule[i].Expect = new(runCase(fx.Schedule[i]))
		}
		out, marshalErr := json.MarshalIndent(fx, "", "  ")
		require.NoError(t, marshalErr)
		require.NoError(t, os.WriteFile(fixturePath, append(out, '\n'), 0o644))
	}
	require.GreaterOrEqual(t, len(fx.Schedule), 40)
	for _, c := range fx.Schedule {
		require.NotNil(t, c.Expect, c.Name)
		assert.Equal(t, *c.Expect, runCase(c), c.Name)
	}
}

func TestActionsFixture(t *testing.T) {
	data, err := os.ReadFile(actionsPath)
	require.NoError(t, err)
	var cases []fixtureCase
	require.NoError(t, json.Unmarshal(data, &cases))
	if *update {
		for i := range cases {
			cases[i].Expect = new(runCase(cases[i]))
		}
		out, marshalErr := json.MarshalIndent(cases, "", "  ")
		require.NoError(t, marshalErr)
		require.NoError(t, os.WriteFile(actionsPath, append(out, '\n'), 0o644))
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			// act & assert
			require.NotNil(t, c.Expect)
			assert.Equal(t, *c.Expect, runCase(c))
		})
	}
}

func TestFuzz(t *testing.T) {
	tests := []struct {
		name          string
		interval      int
		lowest, upper int
	}{
		{name: "short intervals stay", interval: 2, lowest: 2, upper: 2},
		{name: "three days move by one", interval: 3, lowest: 2, upper: 4},
		{name: "forty days move by two", interval: 40, lowest: 38, upper: 42},
		{name: "two hundred days move by ten", interval: 200, lowest: 190, upper: 210},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seen := map[int]bool{}
			for i := range 500 {
				// act
				got := Fuzz(tt.interval, FuzzSeed("alice", int64(i), Forward, i%7), 36500)

				// assert
				assert.GreaterOrEqual(t, got, tt.lowest)
				assert.LessOrEqual(t, got, tt.upper)
				seen[got] = true
			}
			assert.Len(t, seen, tt.upper-tt.lowest+1)
		})
	}
}

func TestFuzzIsStable(t *testing.T) {
	// act
	first := Fuzz(40, "alice:7:fwd:3", 36500)
	second := Fuzz(40, "alice:7:fwd:3", 36500)

	// assert
	assert.Equal(t, first, second)
}
