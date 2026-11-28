package csvio

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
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

const (
	problemQuotes  = "broken quotes"
	problemColumns = "extra columns"
	maxJoined      = 20
)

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

func record(all []string, at int, sep separator) (fields []string, broken bool, last int) {
	fields, broken, open := sep.split(all[at])
	var text strings.Builder
	text.WriteString(all[at])
	for next := at + 1; open && next < len(all) && next-at <= maxJoined; next++ {
		text.WriteString("\n" + all[next])
		joined, joinedBroken, joinedOpen := sep.split(text.String())
		if !joinedOpen {
			if joinedBroken {
				break
			}
			return joined, false, next
		}
	}
	return fields, broken, at
}

func readRows(all []string, from int, lay layout) (rows []Row, header bool, err error) {
	lines, named, err := collect(all, from, lay)
	if err != nil {
		return nil, false, err
	}
	narrow, wide := 0, 0
	for _, entry := range lines {
		if filled(entry.fields) >= 3 {
			wide++
		} else {
			narrow++
		}
	}
	twoColumns := named == nil && !lay.anki && narrow >= wide
	rows = make([]Row, 0, len(lines))
	for _, entry := range lines {
		row := makeRow(entry, rolesFor(named, lay, twoColumns, len(entry.fields)), lay.markup)
		if twoColumns && filled(entry.fields) > 2 && row.Problem == "" {
			fitTwoColumns(&row, entry.fields, lay)
		}
		rows = append(rows, row)
	}
	return rows, named != nil, nil
}

func collect(all []string, from int, lay layout) (lines []parsed, named []role, err error) {
	for i := from; i < len(all); i++ {
		if strings.TrimSpace(all[i]) == "" || divider.MatchString(all[i]) {
			continue
		}
		line := i + 1
		fields, broken, last := record(all, i, lay.sep)
		i = last
		if len(lines) == 0 && named == nil && !lay.anki {
			if named = headerRoles(fields); named != nil {
				continue
			}
		}
		if filled(fields) == 0 && !broken {
			continue
		}
		if len(lines) == MaxRows {
			return nil, nil, ErrTooMany
		}
		lines = append(lines, parsed{line: line, fields: fields, broken: broken})
	}
	return lines, named, nil
}

func fitTwoColumns(row *Row, fields []string, lay layout) {
	if lay.sep.name != "comma" {
		row.Problem = problemColumns
		return
	}
	parts := make([]string, 0, len(fields)-1)
	for _, field := range fields[1:] {
		if value := clean(field, lay.markup); value != "" {
			parts = append(parts, value)
		}
	}
	row.Translation = strings.Join(parts, ", ")
}

func rolesFor(named []role, lay layout, twoColumns bool, count int) []role {
	var roles []role
	switch {
	case lay.anki:
		return ankiRoles(lay.skip, count)
	case named != nil:
		roles = slices.Clone(named)
	case twoColumns:
		return []role{roleTerm, roleTranslation}
	default:
		roles = []role{roleTerm, roleTranscription, roleTranslation}
	}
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
	if !slices.Contains(roles, roleTranscription) {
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
