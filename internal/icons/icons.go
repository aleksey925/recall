package icons

import (
	_ "embed"
	"encoding/json"
	"strings"
	"unicode"
)

//go:embed icons.json
var raw []byte

type Icon struct {
	ID       string   `json:"id"`
	Group    string   `json:"group"`
	Keywords []string `json:"keywords"`
}

var all = mustLoad()

func mustLoad() []Icon {
	var res []Icon
	if err := json.Unmarshal(raw, &res); err != nil {
		panic(err)
	}
	return res
}

func Known(id string) bool {
	for _, icon := range all {
		if icon.ID == id {
			return true
		}
	}
	return false
}

func Match(name string) string {
	words := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return !unicode.IsLetter(r) })
	for _, word := range words {
		forms := []string{word, singular(word)}
		for _, icon := range all {
			for _, keyword := range icon.Keywords {
				if keyword == forms[0] || keyword == forms[1] {
					return icon.ID
				}
			}
		}
	}
	return ""
}

func singular(word string) string {
	switch {
	case strings.HasSuffix(word, "ies"):
		return strings.TrimSuffix(word, "ies") + "y"
	case strings.HasSuffix(word, "s"):
		return strings.TrimSuffix(word, "s")
	}
	return word
}
