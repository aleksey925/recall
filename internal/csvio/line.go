package csvio

import (
	"html"
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

var invisible = strings.NewReplacer(
	"\u200b", "", "\u2060", "", "\ufeff", "",
	"\u00a0", " ", "\u202f", " ", "\u2007", " ",
	"\r\n", "\n", "\r", "\n", "\u2028", "\n", "\u2029", "\n",
)

func lines(text string) []string {
	return strings.Split(norm.NFC.String(invisible.Replace(text)), "\n")
}

type separator struct {
	name   string
	char   rune
	tokens []string
}

func (s separator) split(line string) (fields []string, broken, open bool) {
	switch {
	case s.char == '|':
		trimmed := strings.TrimSpace(line)
		trimmed = strings.TrimSuffix(strings.TrimPrefix(trimmed, "|"), "|")
		fields, broken, open = splitQuoted(trimmed, s.char)
	case s.char != 0:
		fields, broken, open = splitQuoted(line, s.char)
	default:
		fields, broken = splitToken(line, s.tokens)
	}
	return unwrapCurly(fields), broken, open
}

var divider = regexp.MustCompile(`^[\s|:-]*-{3,}[\s|:-]*$`)

func splitToken(line string, tokens []string) (fields []string, broken bool) {
	from, closed := quotedEnd(line)
	if !closed {
		return []string{unquote(line)}, true
	}
	if from > 0 && strings.TrimSpace(line[from:]) == "" {
		return splitToken(unquote(line), tokens)
	}
	at, size := -1, 0
	for _, token := range tokens {
		if i := strings.Index(line[from:], token); i >= 0 && (at < 0 || from+i < at) {
			at, size = from+i, len(token)
		}
	}
	if at < 0 {
		return []string{unquote(line)}, false
	}
	broken = from > 0 && strings.TrimSpace(line[from:at]) != ""
	return []string{unquote(line[:at]), unquote(line[at+size:])}, broken
}

func quotedEnd(line string) (end int, closed bool) {
	start := len(line) - len(strings.TrimLeft(line, " \t"))
	if !strings.HasPrefix(line[start:], `"`) {
		return 0, true
	}
	for i := start + 1; i < len(line); i++ {
		if line[i] != '"' {
			continue
		}
		if i+1 < len(line) && line[i+1] == '"' {
			i++
			continue
		}
		return i + 1, true
	}
	return len(line), false
}

func unquote(field string) string {
	trimmed := strings.TrimSpace(field)
	if len(trimmed) >= 2 && strings.HasPrefix(trimmed, `"`) && strings.HasSuffix(trimmed, `"`) {
		return strings.ReplaceAll(trimmed[1:len(trimmed)-1], `""`, `"`)
	}
	return field
}

func splitQuoted(line string, sep rune) (fields []string, broken, open bool) {
	runes := []rune(line)
	i := 0
	for {
		var b strings.Builder
		start := i
		for start < len(runes) && (runes[start] == ' ' || runes[start] == '\t') && runes[start] != sep {
			start++
		}
		if start < len(runes) && runes[start] == '"' {
			var closed bool
			i, closed = readQuoted(runes, start+1, &b)
			if !closed {
				return append(fields, b.String()), true, true
			}
			tail := i
			for tail < len(runes) && runes[tail] != sep {
				tail++
			}
			if strings.TrimSpace(string(runes[i:tail])) != "" {
				broken = true
			}
		}
		for i < len(runes) && runes[i] != sep {
			b.WriteRune(runes[i])
			i++
		}
		fields = append(fields, b.String())
		if i >= len(runes) {
			return fields, broken, false
		}
		i++
	}
}

func readQuoted(runes []rune, i int, b *strings.Builder) (next int, closed bool) {
	for i < len(runes) {
		if runes[i] != '"' {
			b.WriteRune(runes[i])
			i++
			continue
		}
		if i+1 < len(runes) && runes[i+1] == '"' {
			b.WriteByte('"')
			i += 2
			continue
		}
		return i + 1, true
	}
	return i, false
}

func filled(fields []string) int {
	width := 0
	for i, field := range fields {
		if strings.TrimSpace(field) != "" {
			width = i + 1
		}
	}
	return width
}

var curlyPairs = [][2]string{{"\u201c", "\u201d"}, {"\u201e", "\u201c"}, {"\u00ab", "\u00bb"}}

func unwrapCurly(fields []string) []string {
	if len(fields) < 2 {
		return fields
	}
	for _, pair := range curlyPairs {
		if allWrapped(fields, pair) {
			res := make([]string, len(fields))
			for i, field := range fields {
				trimmed := strings.TrimSpace(field)
				res[i] = strings.TrimSuffix(strings.TrimPrefix(trimmed, pair[0]), pair[1])
			}
			return res
		}
	}
	return fields
}

func allWrapped(fields []string, pair [2]string) bool {
	wrapped := 0
	for _, field := range fields {
		trimmed := strings.TrimSpace(field)
		switch {
		case trimmed == "":
		case strings.HasPrefix(trimmed, pair[0]) && strings.HasSuffix(trimmed, pair[1]) && len(trimmed) > len(pair[0])+len(pair[1]):
			wrapped++
		default:
			return false
		}
	}
	return wrapped >= 2
}

var (
	htmlTag  = regexp.MustCompile(`<[^>]*>`)
	excelBox = regexp.MustCompile(`^="(.*)"$`)
)

func clean(field string, markup bool) string {
	if markup {
		field = html.UnescapeString(htmlTag.ReplaceAllString(field, " "))
	}
	field = strings.TrimSpace(field)
	if m := excelBox.FindStringSubmatch(field); m != nil {
		field = strings.ReplaceAll(m[1], `""`, `"`)
	}
	return strings.Join(strings.Fields(field), " ")
}
