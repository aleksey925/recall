package csvio

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var separators = []separator{
	{name: "semicolon", char: ';'},
	{name: "tab", char: '\t'},
	{name: "pipe", char: '|'},
	{name: "dash", tokens: []string{" - ", " – ", " — "}},
	{name: "equals", tokens: []string{" = "}},
	{name: "comma", char: ','},
	{name: "colon", tokens: []string{": "}},
}

const sampleLines = 50

type role int

const (
	roleSkip role = iota
	roleTerm
	roleTranscription
	roleTranslation
	roleExample
	roleExampleTranslation
)

type layout struct {
	sep    separator
	anki   bool
	markup bool
	skip   map[int]bool
}

type preamble struct {
	sep    *separator
	anki   bool
	markup bool
	skip   map[int]bool
	next   int
}

var ankiSeparators = map[string]string{"tab": "\t", "semicolon": ";", "comma": ",", "pipe": "|", "space": " ", "colon": ":"}

var ankiKey = regexp.MustCompile(`^#(separator|html|tags column|guid column|notetype column|deck column|columns|notetype|deck|tags):(.*)$`)

func readPreamble(all []string) preamble {
	p := preamble{skip: map[int]bool{}}
	for ; p.next < len(all); p.next++ {
		line := strings.TrimSpace(all[p.next])
		if line == "" {
			continue
		}
		if m := ankiKey.FindStringSubmatch(line); m != nil {
			p.anki = true
			p.ankiOption(m[1], strings.TrimSpace(m[2]))
			continue
		}
		if value, ok := strings.CutPrefix(strings.ToLower(line), "sep="); ok && p.sep == nil && len([]rune(value)) == 1 {
			p.sep = separatorOf(value)
			continue
		}
		break
	}
	return p
}

func (p *preamble) ankiOption(key, value string) {
	switch key {
	case "separator":
		p.sep = separatorOf(ankiSeparators[strings.ToLower(value)])
	case "html":
		p.markup = value == "true"
	case "tags column", "guid column", "notetype column", "deck column":
		if n, err := strconv.Atoi(value); err == nil && n > 0 {
			p.skip[n-1] = true
		}
	}
}

func separatorOf(char string) *separator {
	runes := []rune(char)
	if len(runes) != 1 {
		return nil
	}
	for _, sep := range separators {
		if sep.char == runes[0] {
			return &sep
		}
	}
	return &separator{name: "other", char: runes[0]}
}

func detect(data []string) separator {
	best, bestCount := separators[0], 0
	for _, sep := range separators {
		count := 0
		for _, line := range data {
			if fields, _ := sep.split(line); filled(fields) >= 2 {
				count++
			}
		}
		if count > bestCount {
			best, bestCount = sep, count
		}
	}
	return best
}

func sample(all []string, from int) []string {
	var res []string
	for _, line := range all[from:] {
		if strings.TrimSpace(line) != "" {
			res = append(res, line)
			if len(res) == sampleLines {
				break
			}
		}
	}
	return res
}

var headerNames = map[string]role{
	"word": roleTerm, "term": roleTerm, "front": roleTerm, "expression": roleTerm, "question": roleTerm,
	"слово": roleTerm, "термин": roleTerm, "λέξη": roleTerm,
	"transcription": roleTranscription, "pronunciation": roleTranscription, "ipa": roleTranscription, "reading": roleTranscription,
	"транскрипция": roleTranscription, "произношение": roleTranscription,
	"translation": roleTranslation, "meaning": roleTranslation, "definition": roleTranslation, "back": roleTranslation,
	"answer": roleTranslation, "перевод": roleTranslation, "значение": roleTranslation, "μετάφραση": roleTranslation,
	"example": roleExample, "examples": roleExample, "sentence": roleExample, "пример": roleExample, "примеры": roleExample,
	"example translation": roleExampleTranslation, "sentence translation": roleExampleTranslation,
	"перевод примера": roleExampleTranslation,
}

func headerRoles(fields []string) []role {
	roles := make([]role, len(fields))
	known := 0
	for i, field := range fields {
		name := strings.ToLower(clean(field, false))
		if name == "" {
			continue
		}
		r, ok := headerNames[name]
		if !ok {
			return nil
		}
		roles[i] = r
		known++
	}
	if known < 2 || !slices.Contains(roles, roleTerm) || !slices.Contains(roles, roleTranslation) {
		return nil
	}
	return roles
}

func ankiRoles(skip map[int]bool, width int) []role {
	roles := make([]role, width)
	order := []role{roleTerm, roleTranslation}
	for i := range roles {
		if skip[i] || len(order) == 0 {
			continue
		}
		roles[i], order = order[0], order[1:]
	}
	return roles
}
