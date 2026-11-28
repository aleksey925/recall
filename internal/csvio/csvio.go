package csvio

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

const (
	MaxBytes = 5 << 20
	MaxRows  = 20000
)

var (
	//nolint:staticcheck // shown to people as it is
	ErrEncoding = errors.New("Could not read the text: save the file in UTF-8")
	//nolint:staticcheck // shown to people as it is
	ErrNoColumns = errors.New("Could not find the columns: put a word and its translation on one line, separated by ; or a tab")
	ErrTooMany   = fmt.Errorf("the file has more than %d rows", MaxRows)
)

const problemQuotes = "broken quotes"

type Example struct {
	Text        string
	Translation string
}

type Row struct {
	Line          int
	Term          string
	Transcription string
	Translation   string
	Examples      []Example
	Problem       string
}

type Format struct {
	Encoding  string `json:"encoding"`
	Separator string `json:"separator"`
	Header    bool   `json:"header"`
	Anki      bool   `json:"anki"`
}

type Table struct {
	Rows   []Row
	Format Format
}

func Read(r io.Reader) (Table, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return Table{}, fmt.Errorf("read the file: %w", err)
	}
	if len(data) > MaxBytes {
		return Table{}, fmt.Errorf("the file is larger than %d MB", MaxBytes>>20)
	}
	text, encoding, err := decode(data)
	if err != nil {
		return Table{}, err
	}
	all := lines(text)
	pre := readPreamble(all)
	lay := layout{sep: detect(sample(all, pre.next)), anki: pre.anki, markup: pre.markup, skip: pre.skip}
	if pre.sep != nil {
		lay.sep = *pre.sep
	}
	rows, header, err := readRows(all, pre.next, lay)
	if err != nil {
		return Table{}, err
	}
	if len(rows) > 0 && !anyColumns(rows) {
		return Table{}, ErrNoColumns
	}
	return Table{Rows: rows, Format: Format{Encoding: encoding, Separator: lay.sep.name, Header: header, Anki: pre.anki}}, nil
}

type parsed struct {
	line   int
	fields []string
	broken bool
}

func readRows(all []string, from int, lay layout) (rows []Row, header bool, err error) {
	var named []role
	var lines []parsed
	width := 0
	for i := from; i < len(all); i++ {
		if strings.TrimSpace(all[i]) == "" {
			continue
		}
		fields, broken := lay.sep.split(all[i])
		if len(lines) == 0 && !header && !lay.anki {
			if named = headerRoles(fields); named != nil {
				header = true
				continue
			}
		}
		if filled(fields) == 0 && !broken {
			continue
		}
		if len(lines) == MaxRows {
			return nil, false, ErrTooMany
		}
		lines = append(lines, parsed{line: i + 1, fields: fields, broken: broken})
		width = max(width, filled(fields))
	}
	rows = make([]Row, 0, len(lines))
	for _, entry := range lines {
		rows = append(rows, makeRow(entry, rolesFor(named, lay, width, len(entry.fields)), lay.markup))
	}
	return rows, header, nil
}

func rolesFor(named []role, lay layout, width, count int) []role {
	switch {
	case lay.anki:
		return ankiRoles(lay.skip, count)
	case named != nil:
		return named
	case width <= 2:
		return []role{roleTerm, roleTranslation}
	}
	roles := []role{roleTerm, roleTranscription, roleTranslation}
	for len(roles) < count {
		roles = append(roles, roleExample, roleExampleTranslation)
	}
	return roles
}

func makeRow(entry parsed, roles []role, markup bool) Row {
	row := Row{Line: entry.line}
	if entry.broken {
		row.Problem = problemQuotes
	}
	var texts, translations []string
	for i, field := range entry.fields {
		if i >= len(roles) {
			break
		}
		value := clean(field, markup)
		switch roles[i] {
		case roleTerm:
			row.Term = value
		case roleTranscription:
			row.Transcription = value
		case roleTranslation:
			row.Translation = value
		case roleExample:
			texts = append(texts, value)
		case roleExampleTranslation:
			translations = append(translations, value)
		}
	}
	row.Examples = pairExamples(texts, translations)
	if row.Transcription == "" {
		row.Term, row.Transcription = splitTranscription(row.Term)
	}
	return row
}

func pairExamples(texts, translations []string) []Example {
	var res []Example
	for i := range max(len(texts), len(translations)) {
		var ex Example
		if i < len(texts) {
			ex.Text = texts[i]
		}
		if i < len(translations) {
			ex.Translation = translations[i]
		}
		if ex.Text != "" || ex.Translation != "" {
			res = append(res, ex)
		}
	}
	return res
}

var bracketed = regexp.MustCompile(`^(.+?)\s+(?:\[([^\]]+)\]|/([^/]+)/)$`)

func splitTranscription(term string) (word, transcription string) {
	m := bracketed.FindStringSubmatch(term)
	if m == nil {
		return term, ""
	}
	return m[1], strings.TrimSpace(m[2] + m[3])
}

func anyColumns(rows []Row) bool {
	for _, row := range rows {
		if row.Transcription != "" || row.Translation != "" {
			return true
		}
	}
	return false
}

func quote(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

func Write(w io.Writer, rows []Row) error {
	pairs := 0
	for _, row := range rows {
		pairs = max(pairs, len(row.Examples))
	}
	out := bufio.NewWriter(w)
	for _, row := range rows {
		fields := make([]string, 0, 3+2*pairs)
		fields = append(fields, quote(row.Term), quote(row.Transcription), quote(row.Translation))
		for i := range pairs {
			var ex Example
			if i < len(row.Examples) {
				ex = row.Examples[i]
			}
			fields = append(fields, quote(ex.Text), quote(ex.Translation))
		}
		if _, err := out.WriteString(strings.Join(fields, ";") + "\n"); err != nil {
			return fmt.Errorf("write csv: %w", err)
		}
	}
	if err := out.Flush(); err != nil {
		return fmt.Errorf("write csv: %w", err)
	}
	return nil
}
