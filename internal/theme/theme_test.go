package theme

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmbeddedThemesLoad(t *testing.T) {
	// act
	got, err := load(themeFiles)

	// assert
	require.NoError(t, err)
	assert.Equal(t, "#0E0E0F", got[Dark].Color("bg"))
	assert.Equal(t, "#F2F2F7", got[Light].Color("bg"))
}

func TestLoadRefusesAMissingToken(t *testing.T) {
	// arrange
	fsys := fstest.MapFS{
		"themes/light.json": {Data: []byte(`{"scheme":"light","palette":{"bg":"#fff","text":"#000"}}`)},
		"themes/dark.json":  {Data: []byte(`{"scheme":"dark","palette":{"bg":"#000"}}`)},
	}

	// act
	_, err := load(fsys)

	// assert
	require.ErrorContains(t, err, "different tokens")
}

func TestLoadRefusesAnEmptyToken(t *testing.T) {
	// arrange
	fsys := fstest.MapFS{
		"themes/light.json": {Data: []byte(`{"scheme":"light","palette":{"bg":" "}}`)},
		"themes/dark.json":  {Data: []byte(`{"scheme":"dark","palette":{"bg":"#000"}}`)},
	}

	// act
	_, err := load(fsys)

	// assert
	require.ErrorContains(t, err, "empty")
}
