package icons

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestKnown(t *testing.T) {
	// act & assert
	assert.True(t, Known("elephant"))
	assert.False(t, Known("unicorn"))
	assert.False(t, Known(""))
}

func TestMatch(t *testing.T) {
	cases := map[string]string{
		"Animals":                 "elephant",
		"Cafe & Restaurant":       "coffee",
		"City":                    "city",
		"Body":                    "heart",
		"Hobbies & Sport":         "soccer",
		"Holidays & Celebrations": "party",
		"Question Words":          "question",
		"Verbs in -μαι":           "speech",
		"Λέξεις":                  "",
		"":                        "",
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			// act
			got := Match(name)

			// assert
			assert.Equal(t, want, got)
		})
	}
}
