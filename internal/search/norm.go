package search

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var articles = map[string]bool{
	"ο": true, "η": true, "το": true, "οι": true, "τα": true,
	"the": true, "a": true, "an": true,
}

func Norm(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r == 'й':
			space = writeRune(&b, r, space)
		case unicode.IsSpace(r):
			space = true
		default:
			for _, part := range norm.NFD.String(string(r)) {
				if unicode.Is(unicode.Mn, part) || unicode.IsPunct(part) {
					continue
				}
				space = writeRune(&b, fold(part), space)
			}
		}
	}
	return dropArticle(b.String())
}

func writeRune(b *strings.Builder, r rune, space bool) bool {
	if space && b.Len() > 0 {
		b.WriteByte(' ')
	}
	b.WriteRune(r)
	return false
}

func fold(r rune) rune {
	switch r {
	case 'ς':
		return 'σ'
	case 'ё':
		return 'е'
	}
	return r
}

func dropArticle(s string) string {
	first, rest, found := strings.Cut(s, " ")
	if found && articles[first] {
		return rest
	}
	return s
}
