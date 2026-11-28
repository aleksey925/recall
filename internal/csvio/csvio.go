package csvio

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

const (
	MaxBytes = 5 << 20
	MaxRows  = 20000
)

var (
	ErrFormat  = errors.New("File must be UTF-8, semicolon-separated (ReWord format)") //nolint:staticcheck // shown to people as it is
	ErrTooMany = fmt.Errorf("the file has more than %d rows", MaxRows)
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
}

var bom = []byte{0xEF, 0xBB, 0xBF}

func Read(r io.Reader) ([]Row, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read the file: %w", err)
	}
	if len(data) > MaxBytes {
		return nil, fmt.Errorf("the file is larger than %d MB", MaxBytes>>20)
	}
	data = bytes.TrimPrefix(data, bom)
	if !utf8.Valid(data) {
		return nil, ErrFormat
	}
	reader := csv.NewReader(bytes.NewReader(data))
	reader.Comma = ';'
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	var rows []Row
	for {
		record, readErr := reader.Read()
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return nil, ErrFormat
		}
		if len(record) == 1 && strings.TrimSpace(record[0]) == "" {
			continue
		}
		if len(rows) == MaxRows {
			return nil, ErrTooMany
		}
		line, _ := reader.FieldPos(0)
		rows = append(rows, toRow(line, record))
	}
	if len(rows) > 0 && allSingleColumn(rows) {
		return nil, ErrFormat
	}
	return rows, nil
}

func allSingleColumn(rows []Row) bool {
	for _, row := range rows {
		if row.Transcription != "" || row.Translation != "" {
			return false
		}
	}
	return true
}

func field(record []string, i int) string {
	if i < len(record) {
		return strings.TrimSpace(record[i])
	}
	return ""
}

func toRow(line int, record []string) Row {
	row := Row{Line: line, Term: field(record, 0), Transcription: field(record, 1), Translation: field(record, 2)}
	for i := 3; i < len(record); i += 2 {
		ex := Example{Text: field(record, i), Translation: field(record, i+1)}
		if ex.Text != "" || ex.Translation != "" {
			row.Examples = append(row.Examples, ex)
		}
	}
	return row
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
