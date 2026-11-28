package srs

import (
	"slices"
	"strconv"
)

const (
	Forward = "fwd"
	Reverse = "rev"

	StateQueued   = "queued"
	StatePaused   = "paused"
	StateReview   = "review"
	StateMastered = "mastered"
	StateKnown    = "known"

	ActGot         = "got"
	ActMissed      = "missed"
	ActKnown       = "known"
	ActReset       = "reset"
	ActStart       = "start"
	ActPause       = "pause"
	ActStudyAdd    = "study_add"
	ActStudyRemove = "study_remove"
	ActUndo        = "undo"

	secondsPerDay = 86400
)

type Card struct {
	WordID     int64    `json:"word_id"`
	Direction  string   `json:"direction"`
	State      string   `json:"state"`
	Priority   int64    `json:"priority"`
	DueAt      *int64   `json:"due_at"`
	Stability  *float64 `json:"stability"`
	Difficulty *float64 `json:"difficulty"`
	Reps       int      `json:"reps"`
	Lapses     int      `json:"lapses"`
	LastReview *int64   `json:"last_review"`
}

type Study struct {
	CategoryID int64 `json:"category_id"`
	AddedAt    int64 `json:"added_at"`
}

type Action struct {
	ID         string  `json:"id"`
	Action     string  `json:"action"`
	WordID     *int64  `json:"word_id,omitempty"`
	Direction  *string `json:"direction,omitempty"`
	CategoryID *int64  `json:"category_id,omitempty"`
	RefID      *string `json:"ref_id,omitempty"`
	At         int64   `json:"at"`
}

type CardChange struct {
	WordID    int64  `json:"word_id"`
	Direction string `json:"direction"`
	Before    *Card  `json:"before"`
	After     *Card  `json:"after"`
}

type StudyChange struct {
	CategoryID int64  `json:"category_id"`
	Before     *Study `json:"before"`
	After      *Study `json:"after"`
}

type Change struct {
	Cards []CardChange  `json:"cards,omitempty"`
	Study []StudyChange `json:"study,omitempty"`
}

type Rules struct {
	User           string
	MasteredDays   int
	ReviewBothWays bool
}

type World interface {
	WordExists(id int64) bool
	CategoryReadable(id int64) bool
	Prev(refID string) (Change, bool)
}

type State struct {
	Cards map[string]Card
	Study map[int64]Study
}

func NewState() *State {
	return &State{Cards: map[string]Card{}, Study: map[int64]Study{}}
}

func CardKey(wordID int64, direction string) string {
	return strconv.FormatInt(wordID, 10) + ":" + direction
}

type applier struct {
	state  *State
	rules  Rules
	change Change
}

func (ap *applier) card(wordID int64, direction string) (Card, bool) {
	c, ok := ap.state.Cards[CardKey(wordID, direction)]
	return c, ok
}

func (ap *applier) setCard(wordID int64, direction string, after *Card) {
	key := CardKey(wordID, direction)
	var before *Card
	if c, ok := ap.state.Cards[key]; ok {
		before = &c
	}
	if after == nil {
		delete(ap.state.Cards, key)
	} else {
		ap.state.Cards[key] = *after
	}
	ap.change.Cards = append(ap.change.Cards, CardChange{WordID: wordID, Direction: direction, Before: before, After: after})
}

func (ap *applier) setStudy(categoryID int64, after *Study) {
	var before *Study
	if s, ok := ap.state.Study[categoryID]; ok {
		before = &s
	}
	if after == nil {
		delete(ap.state.Study, categoryID)
	} else {
		ap.state.Study[categoryID] = *after
	}
	ap.change.Study = append(ap.change.Study, StudyChange{CategoryID: categoryID, Before: before, After: after})
}

func Apply(state *State, a Action, rules Rules, world World) (Change, bool) {
	ap := &applier{state: state, rules: rules}
	if !ap.run(a, world) {
		return Change{}, false
	}
	return ap.change, true
}

func (ap *applier) run(a Action, world World) bool {
	switch a.Action {
	case ActStudyAdd:
		return a.CategoryID != nil && world.CategoryReadable(*a.CategoryID) && ap.studyAdd(*a.CategoryID, a.At)
	case ActStudyRemove:
		return a.CategoryID != nil && ap.studyRemove(*a.CategoryID)
	case ActUndo:
		return a.RefID != nil && ap.undo(*a.RefID, world)
	}
	return a.WordID != nil && world.WordExists(*a.WordID) && ap.runOnWord(a)
}

func (ap *applier) runOnWord(a Action) bool {
	switch a.Action {
	case ActGot, ActMissed:
		return a.Direction != nil && (*a.Direction == Forward || *a.Direction == Reverse) &&
			ap.answer(*a.WordID, *a.Direction, a.Action == ActGot, a.At)
	case ActKnown:
		return ap.known(*a.WordID)
	case ActReset:
		return ap.reset(*a.WordID)
	case ActStart, ActPause:
		return ap.queue(*a.WordID, a.Action == ActStart, a.At)
	}
	return false
}

func (ap *applier) schedule(c *Card, grade Grade, at int64) int {
	var mem Memory
	var ivl int
	if c.Stability == nil || c.Difficulty == nil {
		mem, ivl = DefaultParams.First(grade)
	} else {
		elapsed := 0
		if c.LastReview != nil {
			elapsed = ElapsedDays(*c.LastReview, at)
		}
		mem, ivl = DefaultParams.Next(Memory{Stability: *c.Stability, Difficulty: *c.Difficulty}, elapsed, grade)
	}
	seed := FuzzSeed(ap.rules.User, c.WordID, c.Direction, c.Reps)
	c.Stability, c.Difficulty, c.LastReview = new(mem.Stability), new(mem.Difficulty), new(at)
	c.DueAt = new(at + int64(Fuzz(ivl, seed, DefaultParams.MaximumInterval))*secondsPerDay)
	c.State = StateReview
	return ivl
}

func (ap *applier) answer(wordID int64, direction string, got bool, at int64) bool {
	c, exists := ap.card(wordID, direction)
	learning := !exists || c.State == StateQueued || c.State == StatePaused
	switch {
	case learning && got && direction == Forward:
		c = Card{WordID: wordID, Direction: direction}
		ivl := ap.schedule(&c, Good, at)
		ap.master(&c, ivl)
		ap.setCard(wordID, direction, &c)
		return true
	case !exists || c.State != StateReview:
		return false
	case !got:
		ap.schedule(&c, Again, at)
		c.Lapses++
		ap.setCard(wordID, direction, &c)
		return true
	}
	ivl := ap.schedule(&c, Good, at)
	c.Reps++
	ap.master(&c, ivl)
	ap.setCard(wordID, direction, &c)
	if _, hasReverse := ap.card(wordID, Reverse); direction == Forward && ap.rules.ReviewBothWays && !hasReverse {
		ap.setCard(wordID, Reverse, &Card{WordID: wordID, Direction: Reverse, State: StateReview, DueAt: new(at + secondsPerDay)})
	}
	return true
}

func (ap *applier) master(c *Card, ivl int) {
	if ivl >= ap.rules.MasteredDays {
		c.State = StateMastered
		c.DueAt = nil
	}
}

func (ap *applier) known(wordID int64) bool {
	for _, direction := range []string{Forward, Reverse} {
		c, exists := ap.card(wordID, direction)
		if !exists {
			c = Card{WordID: wordID, Direction: direction}
		}
		c.State, c.DueAt = StateKnown, nil
		ap.setCard(wordID, direction, &c)
	}
	return true
}

func (ap *applier) reset(wordID int64) bool {
	done := false
	for _, direction := range []string{Forward, Reverse} {
		if _, exists := ap.card(wordID, direction); exists {
			ap.setCard(wordID, direction, nil)
			done = true
		}
	}
	return done
}

func (ap *applier) queue(wordID int64, start bool, at int64) bool {
	c, exists := ap.card(wordID, Forward)
	if exists && c.State != StateQueued && c.State != StatePaused {
		return false
	}
	if !exists {
		c = Card{WordID: wordID, Direction: Forward}
	}
	if start {
		c.State, c.Priority = StateQueued, at
	} else {
		c.State = StatePaused
	}
	ap.setCard(wordID, Forward, &c)
	return true
}

func (ap *applier) studyAdd(categoryID, at int64) bool {
	if _, ok := ap.state.Study[categoryID]; ok {
		return false
	}
	ap.setStudy(categoryID, &Study{CategoryID: categoryID, AddedAt: at})
	return true
}

func (ap *applier) studyRemove(categoryID int64) bool {
	if _, ok := ap.state.Study[categoryID]; !ok {
		return false
	}
	ap.setStudy(categoryID, nil)
	return true
}

func (ap *applier) undo(refID string, world World) bool {
	prev, ok := world.Prev(refID)
	if !ok {
		return false
	}
	for _, ch := range prev.Cards {
		cur, exists := ap.card(ch.WordID, ch.Direction)
		if !sameCard(cur, exists, ch.After) {
			return false
		}
	}
	for _, ch := range prev.Study {
		cur, exists := ap.state.Study[ch.CategoryID]
		if exists != (ch.After != nil) || (exists && cur != *ch.After) {
			return false
		}
	}
	for _, ch := range slices.Backward(prev.Cards) {
		ap.setCard(ch.WordID, ch.Direction, ch.Before)
	}
	for _, ch := range slices.Backward(prev.Study) {
		ap.setStudy(ch.CategoryID, ch.Before)
	}
	return true
}

func sameCard(cur Card, exists bool, want *Card) bool {
	if !exists || want == nil {
		return exists == (want != nil)
	}
	return cur.WordID == want.WordID && cur.Direction == want.Direction && cur.State == want.State &&
		cur.Priority == want.Priority && cur.Reps == want.Reps && cur.Lapses == want.Lapses &&
		eqPtr(cur.DueAt, want.DueAt) && eqPtr(cur.Stability, want.Stability) && eqPtr(cur.Difficulty, want.Difficulty) &&
		eqPtr(cur.LastReview, want.LastReview)
}

func eqPtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
