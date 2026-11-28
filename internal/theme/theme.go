package theme

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
)

//go:embed themes/*.json
var themeFiles embed.FS

const (
	Light = "light"
	Dark  = "dark"
)

type Theme struct {
	ID            string            `json:"-"`
	Scheme        string            `json:"scheme"`
	FontSmoothing string            `json:"fontSmoothing"`
	Palette       map[string]string `json:"palette"`
}

func (t Theme) Color(token string) string { return t.Palette[token] }

var themes = mustLoad(themeFiles)

func Get(id string) Theme { return themes[id] }

func mustLoad(fsys fs.FS) map[string]Theme {
	res, err := load(fsys)
	if err != nil {
		panic(err)
	}
	return res
}

func load(fsys fs.FS) (map[string]Theme, error) {
	res := map[string]Theme{}
	for _, id := range []string{Light, Dark} {
		data, err := fs.ReadFile(fsys, "themes/"+id+".json")
		if err != nil {
			return nil, fmt.Errorf("theme %s: %w", id, err)
		}
		var t Theme
		if err = json.Unmarshal(data, &t); err != nil {
			return nil, fmt.Errorf("theme %s: %w", id, err)
		}
		if t.Scheme != id {
			return nil, fmt.Errorf("theme %s: scheme is %q", id, t.Scheme)
		}
		t.ID = id
		res[id] = t
	}
	want := slices.Sorted(maps.Keys(res[Light].Palette))
	got := slices.Sorted(maps.Keys(res[Dark].Palette))
	if !slices.Equal(want, got) {
		return nil, fmt.Errorf("the themes name different tokens: light %s, dark %s",
			strings.Join(want, " "), strings.Join(got, " "))
	}
	for id, t := range res {
		for key, value := range t.Palette {
			if strings.TrimSpace(value) == "" {
				return nil, fmt.Errorf("theme %s: token %s is empty", id, key)
			}
		}
	}
	return res, nil
}
