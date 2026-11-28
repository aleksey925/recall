package srs

import (
	"encoding/json"
	"flag"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	fixturePath   = "../../testdata/srs.json"
	paramsPath    = "../../testdata/fsrs_params.json"
	fixtureChains = 60
	fixtureStart  = int64(1767225600)
)

var update = flag.Bool("update", false, "rewrite testdata/srs.json from this implementation")

type fixtureStep struct {
	At    int64  `json:"at"`
	Grade string `json:"grade"`
}

type fixtureState struct {
	Stability  float64 `json:"stability"`
	Difficulty float64 `json:"difficulty"`
	Interval   int     `json:"interval"`
}

type fixtureChain struct {
	Steps  []fixtureStep  `json:"steps"`
	Expect []fixtureState `json:"expect"`
}

type fixture struct {
	Chains []fixtureChain `json:"chains"`
}

var gradeNames = map[string]Grade{"again": Again, "good": Good}

func replay(steps []fixtureStep) []fixtureState {
	res := make([]fixtureState, 0, len(steps))
	var mem Memory
	var last int64
	for i, st := range steps {
		var ivl int
		if i == 0 {
			mem, ivl = DefaultParams.First(gradeNames[st.Grade])
		} else {
			mem, ivl = DefaultParams.Next(mem, ElapsedDays(last, st.At), gradeNames[st.Grade])
		}
		last = st.At
		res = append(res, fixtureState{Stability: mem.Stability, Difficulty: mem.Difficulty, Interval: ivl})
	}
	return res
}

func generateChains() []fixtureChain {
	rng := rand.New(rand.NewPCG(20261125, 1))
	res := make([]fixtureChain, 0, fixtureChains)
	for range fixtureChains {
		at := fixtureStart + rng.Int64N(365*secondsInDay)
		steps := make([]fixtureStep, 2+rng.IntN(14))
		for j := range steps {
			grade := "good"
			if rng.Float64() < 0.25 {
				grade = "again"
			}
			steps[j] = fixtureStep{At: at, Grade: grade}
			at += 60 + rng.Int64N(90*secondsInDay)
		}
		res = append(res, fixtureChain{Steps: steps, Expect: replay(steps)})
	}
	return res
}

func TestFixture(t *testing.T) {
	if *update {
		var current scheduleFixture
		if old, readErr := os.ReadFile(fixturePath); readErr == nil {
			_ = json.Unmarshal(old, &current)
		}
		current.Chains = generateChains()
		data, err := json.MarshalIndent(current, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(fixturePath, append(data, '\n'), 0o644))
	}
	data, err := os.ReadFile(fixturePath)
	require.NoError(t, err)
	var fx fixture
	require.NoError(t, json.Unmarshal(data, &fx))
	require.GreaterOrEqual(t, len(fx.Chains), 40)

	for i, chain := range fx.Chains {
		assert.Equal(t, chain.Expect, replay(chain.Steps), "chain %d", i)
	}
}

func TestDefaultParamsMatchSharedFile(t *testing.T) {
	// arrange
	data, err := os.ReadFile(paramsPath)
	require.NoError(t, err)

	// act
	var shared Params
	require.NoError(t, json.Unmarshal(data, &shared))

	// assert
	assert.Equal(t, DefaultParams, shared)
}

func TestFirst(t *testing.T) {
	tests := []struct {
		name  string
		grade Grade
		want  Memory
		ivl   int
	}{
		{name: "again", grade: Again, want: Memory{Stability: 0.4026, Difficulty: 7.1949}, ivl: 1},
		{name: "good", grade: Good, want: Memory{Stability: 3.173, Difficulty: 5.2824}, ivl: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// act
			mem, ivl := DefaultParams.First(tt.grade)

			// assert
			assert.Equal(t, tt.want, mem)
			assert.Equal(t, tt.ivl, ivl)
		})
	}
}

func TestNextAgainNeverRaisesStability(t *testing.T) {
	// arrange
	start := Memory{Stability: 40, Difficulty: 5}

	// act
	mem, ivl := DefaultParams.Next(start, 40, Again)

	// assert
	assert.Less(t, mem.Stability, start.Stability)
	assert.Greater(t, mem.Difficulty, start.Difficulty)
	assert.GreaterOrEqual(t, ivl, 1)
}

func TestElapsedDays(t *testing.T) {
	tests := []struct {
		name     string
		last, at int64
		want     int
	}{
		{name: "same moment", last: 1000, at: 1000, want: 0},
		{name: "a second short of a day", last: 0, at: secondsInDay - 1, want: 0},
		{name: "a day", last: 0, at: secondsInDay, want: 1},
		{name: "clock went back", last: 5000, at: 1000, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// act & assert
			assert.Equal(t, tt.want, ElapsedDays(tt.last, tt.at))
		})
	}
}
