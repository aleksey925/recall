package search

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type normCase struct {
	In   string `json:"in"`
	Want string `json:"want"`
	Note string `json:"note"`
}

func TestNormFixture(t *testing.T) {
	data, err := os.ReadFile("../../testdata/norm.json")
	require.NoError(t, err)
	var cases []normCase
	require.NoError(t, json.Unmarshal(data, &cases))
	require.GreaterOrEqual(t, len(cases), 60)

	for _, tc := range cases {
		t.Run(tc.Note, func(t *testing.T) {
			// act & assert
			assert.Equal(t, tc.Want, Norm(tc.In), "input %q", tc.In)
		})
	}
}
