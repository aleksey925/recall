package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/aleksey925/recall/internal/srs"
	"github.com/aleksey925/recall/internal/store"
)

const (
	maxActions     = 500
	maxActionID    = 64
	futureSlack    = 5 * 60
	oldestActionAt = 30 * 24 * 60 * 60
)

type actionsRequest struct {
	Actions []srs.Action `json:"actions"`
}

type actionResult struct {
	ID     string `json:"id"`
	Result string `json:"result"`
}

func (wb *Web) apiActions(w http.ResponseWriter, r *http.Request) {
	var req actionsRequest
	if err := decodeJSON(w, r, &req); err != nil {
		fail(w, r, err)
		return
	}
	if len(req.Actions) > maxActions {
		fail(w, r, &store.ValidationError{Field: "actions", Message: fmt.Sprintf("more than %d actions", maxActions)})
		return
	}
	now := time.Now().Unix()
	for i := range req.Actions {
		if at := req.Actions[i].At; at > now+futureSlack || at < now-oldestActionAt {
			req.Actions[i].At = now
		}
	}
	slices.SortStableFunc(req.Actions, func(a, b srs.Action) int { return int(a.At - b.At) })
	wb.write(w, r, func(tx *store.Tx, user string) (result, error) {
		settings, err := tx.Settings(user)
		if err != nil {
			return nil, err
		}
		rules := srs.Rules{User: user, MasteredDays: settings.MasteredDays, ReviewBothWays: settings.ReviewBothWays}
		results := make([]actionResult, 0, len(req.Actions))
		for _, a := range req.Actions {
			res, applyErr := applyAction(tx, user, rules, a)
			if applyErr != nil {
				return nil, applyErr
			}
			results = append(results, actionResult{ID: a.ID, Result: res})
		}
		return result{"results": results}, nil
	})
}

type txWorld struct {
	tx   *store.Tx
	user string
}

func (w txWorld) WordExists(id int64) bool {
	_, _, err := w.tx.ReadableWord(w.user, id)
	return err == nil
}

func (w txWorld) CategoryReadable(id int64) bool {
	_, err := w.tx.ReadableCategory(w.user, id)
	return err == nil
}

func (w txWorld) Prev(refID string) (srs.Change, bool) {
	ref, err := w.tx.ActionByID(w.user, refID)
	if err != nil || ref.Result != store.ResultApplied || ref.PrevJSON == nil {
		return srs.Change{}, false
	}
	var change srs.Change
	if json.Unmarshal([]byte(*ref.PrevJSON), &change) != nil {
		return srs.Change{}, false
	}
	return change, true
}

func applyAction(tx *store.Tx, user string, rules srs.Rules, a srs.Action) (string, error) {
	if a.ID == "" || len(a.ID) > maxActionID {
		return store.ResultSkipped, nil
	}
	if res, found, err := tx.ActionResult(user, a.ID); err != nil || found {
		return res, err
	}
	world := txWorld{tx: tx, user: user}
	state, err := loadState(tx, user, a, world)
	if err != nil {
		return "", err
	}
	res, prev := store.ResultSkipped, (*string)(nil)
	if change, ok := srs.Apply(state, a, rules, world); ok {
		if prev, err = keepChange(tx, user, a, change); err != nil {
			return "", err
		}
		res = store.ResultApplied
	}
	err = tx.SaveAction(user, store.Action{
		ID: a.ID, Action: a.Action, WordID: a.WordID, Direction: a.Direction, CategoryID: a.CategoryID, RefID: a.RefID,
		PrevJSON: prev, Result: res, At: a.At,
	})
	return res, err
}

func loadState(tx *store.Tx, user string, a srs.Action, world txWorld) (*srs.State, error) {
	state := srs.NewState()
	var words, categories []int64
	if a.WordID != nil {
		words = append(words, *a.WordID)
	}
	if a.CategoryID != nil {
		categories = append(categories, *a.CategoryID)
	}
	if a.Action == srs.ActUndo && a.RefID != nil {
		if prev, ok := world.Prev(*a.RefID); ok {
			for _, ch := range prev.Cards {
				words = append(words, ch.WordID)
			}
			for _, ch := range prev.Study {
				categories = append(categories, ch.CategoryID)
			}
		}
	}
	for _, wordID := range words {
		cards, err := tx.Cards(user, wordID)
		if err != nil {
			return nil, err
		}
		for _, c := range cards {
			state.Cards[srs.CardKey(c.WordID, c.Direction)] = srs.Card{
				WordID: c.WordID, Direction: c.Direction, State: c.State, Priority: c.Priority, DueAt: c.DueAt,
				Stability: c.Stability, Difficulty: c.Difficulty, Reps: c.Reps, Lapses: c.Lapses, LastReview: c.LastReview,
			}
		}
	}
	for _, categoryID := range categories {
		entry, active, err := tx.StudyEntry(user, categoryID)
		if err != nil {
			return nil, err
		}
		if active {
			state.Study[categoryID] = srs.Study{CategoryID: categoryID, AddedAt: entry.AddedAt}
		}
	}
	return state, nil
}

func saveChange(tx *store.Tx, user string, change srs.Change) error {
	for _, ch := range change.Cards {
		var err error
		if ch.After == nil {
			err = tx.DeleteCard(user, ch.WordID, ch.Direction)
		} else {
			c := ch.After
			err = tx.PutCard(user, store.Card{
				WordID: c.WordID, Direction: c.Direction, State: c.State, Priority: c.Priority, DueAt: c.DueAt,
				Stability: c.Stability, Difficulty: c.Difficulty, Reps: c.Reps, Lapses: c.Lapses, LastReview: c.LastReview,
			})
		}
		if err != nil {
			return err
		}
	}
	for _, ch := range change.Study {
		var err error
		if ch.After == nil {
			err = tx.StudyRemove(user, ch.CategoryID)
		} else {
			err = tx.PutStudy(user, ch.CategoryID, ch.After.AddedAt)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func keepChange(tx *store.Tx, user string, a srs.Action, change srs.Change) (*string, error) {
	if err := saveChange(tx, user, change); err != nil {
		return nil, err
	}
	data, err := json.Marshal(change)
	if err != nil {
		return nil, fmt.Errorf("encode the change: %w", err)
	}
	if a.Action == srs.ActUndo && a.RefID != nil {
		if setErr := tx.SetActionResult(*a.RefID, store.ResultUndone); setErr != nil {
			return nil, setErr
		}
	}
	return new(string(data)), nil
}
