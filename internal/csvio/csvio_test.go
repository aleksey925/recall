package csvio

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadReWordFiles(t *testing.T) {
	for _, name := range []string{"1.1.csv", "sample_el.csv"} {
		t.Run(name, func(t *testing.T) {
			// arrange
			data, err := os.ReadFile("../../testdata/csv/" + name)
			require.NoError(t, err)

			// act
			table, err := Read(bytes.NewReader(data))

			// assert
			require.NoError(t, err)
			assert.Equal(t, Format{Encoding: "UTF-8", Separator: "semicolon"}, table.Format)
			assert.Len(t, table.Rows, strings.Count(string(data), "\n"))
			for _, row := range table.Rows {
				assert.NotEmpty(t, row.Term)
				assert.NotEmpty(t, row.Translation)
				assert.Empty(t, row.Problem)
			}
		})
	}
}

func TestReadIsLenient(t *testing.T) {
	// arrange
	input := "\xEF\xBB\xBF\"μπορώ\";\"боро\";\"мочь\";\"\";\"\"\r\nο πατέρας;о патэрас;отец;\"Ο \"\"πατέρας\"\" μου.\";Мой отец.\r\n\r\n\"θέλω\";\"\";\"хотеть\"\n"

	// act
	table, err := Read(strings.NewReader(input))

	// assert
	require.NoError(t, err)
	assert.Equal(t, []Row{
		{Line: 1, Term: "μπορώ", Transcription: "боро", Translation: "мочь"},
		{Line: 2, Term: "ο πατέρας", Transcription: "о патэрас", Translation: "отец",
			Examples: []Example{{Text: `Ο "πατέρας" μου.`, Translation: "Мой отец."}}},
		{Line: 4, Term: "θέλω", Translation: "хотеть"},
	}, table.Rows)
}

func TestReadShapes(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		rows   []Row
		format Format
	}{
		{
			name:   "tab separated, as copied from a spreadsheet",
			input:  "σπίτι\tдом\nνερό\tвода",
			rows:   []Row{{Line: 1, Term: "σπίτι", Translation: "дом"}, {Line: 2, Term: "νερό", Translation: "вода"}},
			format: Format{Encoding: "UTF-8", Separator: "tab"},
		},
		{
			name:  "comma separated with quotes",
			input: "\"apple\",\"ˈæpəl\",\"яблоко, плод\"\n\"water\",\"\",\"вода\"\n",
			rows: []Row{
				{Line: 1, Term: "apple", Transcription: "ˈæpəl", Translation: "яблоко, плод"},
				{Line: 2, Term: "water", Translation: "вода"},
			},
			format: Format{Encoding: "UTF-8", Separator: "comma"},
		},
		{
			name:   "semicolons win over commas inside the fields",
			input:  "μπορώ;боро;мочь, уметь\nθέλω;тэло;хотеть, желать\n",
			rows:   []Row{{Line: 1, Term: "μπορώ", Transcription: "боро", Translation: "мочь, уметь"}, {Line: 2, Term: "θέλω", Transcription: "тэло", Translation: "хотеть, желать"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
		{
			name:   "pipe separated",
			input:  "σπίτι | дом\n",
			rows:   []Row{{Line: 1, Term: "σπίτι", Translation: "дом"}},
			format: Format{Encoding: "UTF-8", Separator: "pipe"},
		},
		{
			name:  "a list written by hand with dashes of any kind",
			input: "σπίτι - дом, жилище\nκάποιος — кто-то\nνερό – вода\n",
			rows: []Row{
				{Line: 1, Term: "σπίτι", Translation: "дом, жилище"},
				{Line: 2, Term: "κάποιος", Translation: "кто-то"},
				{Line: 3, Term: "νερό", Translation: "вода"},
			},
			format: Format{Encoding: "UTF-8", Separator: "dash"},
		},
		{
			name:   "a dash list with the transcription in brackets",
			input:  "apple [ˈæpəl] - яблоко\nwater /ˈwɔːtə/ - вода\n",
			rows:   []Row{{Line: 1, Term: "apple", Transcription: "ˈæpəl", Translation: "яблоко"}, {Line: 2, Term: "water", Transcription: "ˈwɔːtə", Translation: "вода"}},
			format: Format{Encoding: "UTF-8", Separator: "dash"},
		},
		{
			name:   "a dash list with the word in quotes",
			input:  "\"σπίτι\" - дом\n\"say \"\"hi\"\"\" — привет\n",
			rows:   []Row{{Line: 1, Term: "σπίτι", Translation: "дом"}, {Line: 2, Term: `say "hi"`, Translation: "привет"}},
			format: Format{Encoding: "UTF-8", Separator: "dash"},
		},
		{
			name:   "a dash list with every line in quotes, as a spreadsheet saves one column",
			input:  "\"apple - яблоко, плод\"\n\"pear - груша\"\n",
			rows:   []Row{{Line: 1, Term: "apple", Translation: "яблоко, плод"}, {Line: 2, Term: "pear", Translation: "груша"}},
			format: Format{Encoding: "UTF-8", Separator: "dash"},
		},
		{
			name:  "a dash list line with text after the closing quote or no closing quote is broken",
			input: "\"apple\" [ˈæpəl] - яблоко\n\"σπίτι - дом\nνερό - вода\n",
			rows: []Row{
				{Line: 1, Term: `"apple"`, Transcription: "ˈæpəl", Translation: "яблоко", Problem: "broken quotes"},
				{Line: 2, Term: `"σπίτι - дом`, Problem: "broken quotes"},
				{Line: 3, Term: "νερό", Translation: "вода"},
			},
			format: Format{Encoding: "UTF-8", Separator: "dash"},
		},
		{
			name: "dashes inside quoted fields do not split them",
			input: "  \"1878 — η αγγλοκρατία\";\"1878 — и англократиа\";\"1878 — британское управление\";" +
				"\"Το 1878 άρχισε η αγγλοκρατία.\";\"В 1878 году началось британское правление.\"\n" +
				"\t\"2008 — η ευρωζώνη\";\"2008 — и эврозони\";\"2008 — вступление в еврозону\";" +
				"\"Η Κύπρος μπήκε στην ευρωζώνη το 2008.\";\"Кипр вошёл в еврозону в 2008 году.\"\n",
			rows: []Row{
				{Line: 1, Term: "1878 — η αγγλοκρατία", Transcription: "1878 — и англократиа", Translation: "1878 — британское управление",
					Examples: []Example{{Text: "Το 1878 άρχισε η αγγλοκρατία.", Translation: "В 1878 году началось британское правление."}}},
				{Line: 2, Term: "2008 — η ευρωζώνη", Transcription: "2008 — и эврозони", Translation: "2008 — вступление в еврозону",
					Examples: []Example{{Text: "Η Κύπρος μπήκε στην ευρωζώνη το 2008.", Translation: "Кипр вошёл в еврозону в 2008 году."}}},
			},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
		{
			name:   "equals and colons inside quoted fields do not split them",
			input:  "\"a = b: c\";\"\";\"а\"\n\"d = e: f\";\"\";\"д\"\n",
			rows:   []Row{{Line: 1, Term: "a = b: c", Translation: "а"}, {Line: 2, Term: "d = e: f", Translation: "д"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
		{
			name:   "a line break inside quotes",
			input:  "\"run\";\"\";\"бежать\nбегать\"\n\"go\";\"\";\"идти\"\n",
			rows:   []Row{{Line: 1, Term: "run", Translation: "бежать бегать"}, {Line: 3, Term: "go", Translation: "идти"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
		{
			name:   "two line breaks inside quotes",
			input:  "\"run\";\"\";\"бежать\nбегать\nноситься\"\n\"go\";\"\";\"идти\"\n",
			rows:   []Row{{Line: 1, Term: "run", Translation: "бежать бегать носиться"}, {Line: 4, Term: "go", Translation: "идти"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
		{
			name:   "tabs win over semicolons inside the translations",
			input:  "run\tбежать; бегать\ngo\tидти; ходить\n",
			rows:   []Row{{Line: 1, Term: "run", Translation: "бежать; бегать"}, {Line: 2, Term: "go", Translation: "идти; ходить"}},
			format: Format{Encoding: "UTF-8", Separator: "tab"},
		},
		{
			name:   "a dash wins over semicolons inside the translations",
			input:  "σπίτι - дом; жилище\nνερό - вода; влага\n",
			rows:   []Row{{Line: 1, Term: "σπίτι", Translation: "дом; жилище"}, {Line: 2, Term: "νερό", Translation: "вода; влага"}},
			format: Format{Encoding: "UTF-8", Separator: "dash"},
		},
		{
			name:   "a colon wins over commas inside the translations",
			input:  "run: бежать, бегать\ngo: идти, ходить\n",
			rows:   []Row{{Line: 1, Term: "run", Translation: "бежать, бегать"}, {Line: 2, Term: "go", Translation: "идти, ходить"}},
			format: Format{Encoding: "UTF-8", Separator: "colon"},
		},
		{
			name:  "an unquoted comma in one translation of a comma list",
			input: "run,бежать, бегать\ngo,идти\nsee,видеть\n",
			rows: []Row{
				{Line: 1, Term: "run", Translation: "бежать, бегать"},
				{Line: 2, Term: "go", Translation: "идти"},
				{Line: 3, Term: "see", Translation: "видеть"},
			},
			format: Format{Encoding: "UTF-8", Separator: "comma"},
		},
		{
			name:  "one row with an extra column does not move the others",
			input: "run;бежать\ngo;идти;verb\nsee;видеть\n",
			rows: []Row{
				{Line: 1, Term: "run", Translation: "бежать"},
				{Line: 2, Term: "go", Translation: "идти", Problem: "extra columns"},
				{Line: 3, Term: "see", Translation: "видеть"},
			},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
		{
			name:  "columns after the header are pairs of examples",
			input: "word;translation\nrun;бежать;I run.;Я бегу.\n",
			rows: []Row{{Line: 2, Term: "run", Translation: "бежать",
				Examples: []Example{{Text: "I run.", Translation: "Я бегу."}}}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon", Header: true},
		},
		{
			name:   "an unknown name in the header is skipped",
			input:  "word;translation;notes\nrun;бежать;verb\n",
			rows:   []Row{{Line: 2, Term: "run", Translation: "бежать"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon", Header: true},
		},
		{
			name:   "a Markdown table",
			input:  "| word | translation |\n|---|---|\n| run | бежать |\n",
			rows:   []Row{{Line: 3, Term: "run", Translation: "бежать"}},
			format: Format{Encoding: "UTF-8", Separator: "pipe", Header: true},
		},
		{
			name:   "brackets stay in the word when the file has a transcription column",
			input:  "\"look after [sb]\";\"\";\"присматривать\"\n\"μπορώ\";\"боро\";\"мочь\"\n",
			rows:   []Row{{Line: 1, Term: "look after [sb]", Translation: "присматривать"}, {Line: 2, Term: "μπορώ", Transcription: "боро", Translation: "мочь"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
		{
			name:   "a tab before the opening quote",
			input:  "\t\"σπίτι\";\t\"дом; жилище\"\n",
			rows:   []Row{{Line: 1, Term: "σπίτι", Translation: "дом; жилище"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
		{
			name:   "equals",
			input:  "σπίτι = дом\n",
			rows:   []Row{{Line: 1, Term: "σπίτι", Translation: "дом"}},
			format: Format{Encoding: "UTF-8", Separator: "equals"},
		},
		{
			name:   "colon",
			input:  "σπίτι: дом\nνερό: вода\n",
			rows:   []Row{{Line: 1, Term: "σπίτι", Translation: "дом"}, {Line: 2, Term: "νερό", Translation: "вода"}},
			format: Format{Encoding: "UTF-8", Separator: "colon"},
		},
		{
			name:   "a header row is skipped",
			input:  "Word;Transcription;Translation\nσπίτι;спити;дом\n",
			rows:   []Row{{Line: 2, Term: "σπίτι", Transcription: "спити", Translation: "дом"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon", Header: true},
		},
		{
			name:  "a header sets the order of the columns",
			input: "перевод\tслово\tпример\tперевод примера\nдом\tσπίτι\tΤο σπίτι.\tДом.\n",
			rows: []Row{{Line: 2, Term: "σπίτι", Translation: "дом",
				Examples: []Example{{Text: "Το σπίτι.", Translation: "Дом."}}}},
			format: Format{Encoding: "UTF-8", Separator: "tab", Header: true},
		},
		{
			name:   "an Anki export keeps the first two fields and drops markup and tags",
			input:  "#separator:tab\n#html:true\n#tags column:3\nσπίτι<br>\tдом&nbsp;&amp; жилище\tgreek::nouns\n",
			rows:   []Row{{Line: 4, Term: "σπίτι", Translation: "дом & жилище"}},
			format: Format{Encoding: "UTF-8", Separator: "tab", Anki: true},
		},
		{
			name:   "an Anki export with its own columns before the fields",
			input:  "#separator:semicolon\n#guid column:1\n#notetype column:2\nabc123;Basic;σπίτι;дом;tag\n",
			rows:   []Row{{Line: 4, Term: "σπίτι", Translation: "дом"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon", Anki: true},
		},
		{
			name:   "the separator Excel names in the first line",
			input:  "sep=,\nσπίτι,дом\n",
			rows:   []Row{{Line: 2, Term: "σπίτι", Translation: "дом"}},
			format: Format{Encoding: "UTF-8", Separator: "comma"},
		},
		{
			name:   "curly quotes from a phone keyboard",
			input:  "“σπίτι”;“спити”;“дом”\n«νερό»;«нэро»;«вода»\n",
			rows:   []Row{{Line: 1, Term: "σπίτι", Transcription: "спити", Translation: "дом"}, {Line: 2, Term: "νερό", Transcription: "нэро", Translation: "вода"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
		{
			name:   "a value Excel keeps as text",
			input:  "=\"007\";\"агент\"\n",
			rows:   []Row{{Line: 1, Term: "007", Translation: "агент"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
		{
			name:   "old Mac line ends and no line end at the end",
			input:  "a;b;c\rd;e;f",
			rows:   []Row{{Line: 1, Term: "a", Transcription: "b", Translation: "c"}, {Line: 2, Term: "d", Transcription: "e", Translation: "f"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
		{
			name:   "spaces, invisible characters and split accents are cleaned",
			input:  "  σπι\u0301τι \u00a0 ;\u200b  дом   большой ;\n",
			rows:   []Row{{Line: 1, Term: "σπίτι", Translation: "дом большой"}},
			format: Format{Encoding: "UTF-8", Separator: "semicolon"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// act
			table, err := Read(strings.NewReader(tt.input))

			// assert
			require.NoError(t, err)
			assert.Equal(t, Table{Rows: tt.rows, Format: tt.format}, table)
		})
	}
}

func TestReadEncodings(t *testing.T) {
	tests := []struct {
		name     string
		input    []byte
		encoding string
		rows     []Row
	}{
		{
			name:     "UTF-16 with a byte order mark",
			input:    append([]byte{0xFF, 0xFE}, utf16le("σπίτι;дом\n")...),
			encoding: "UTF-16",
			rows:     []Row{{Line: 1, Term: "σπίτι", Translation: "дом"}},
		},
		{
			name:     "UTF-16 big endian",
			input:    append([]byte{0xFE, 0xFF}, utf16be("σπίτι;дом\n")...),
			encoding: "UTF-16",
			rows:     []Row{{Line: 1, Term: "σπίτι", Translation: "дом"}},
		},
		{
			name:     "UTF-16 without a byte order mark",
			input:    utf16le("house;дом\n"),
			encoding: "UTF-16",
			rows:     []Row{{Line: 1, Term: "house", Translation: "дом"}},
		},
		{
			name:     "Windows-1251",
			input:    []byte("house;\xe4\xee\xec\nworld;\xec\xe8\xf0\n"),
			encoding: "Windows-1251",
			rows:     []Row{{Line: 1, Term: "house", Translation: "дом"}, {Line: 2, Term: "world", Translation: "мир"}},
		},
		{
			name:     "Windows-1252 with dashes and quotes that are not letters",
			input:    []byte("M\xe4dchen \x96 girl\nJunge \x96 boy\n"),
			encoding: "Windows-1252",
			rows:     []Row{{Line: 1, Term: "Mädchen", Translation: "girl"}, {Line: 2, Term: "Junge", Translation: "boy"}},
		},
		{
			name:     "Windows-1252",
			input:    []byte("caf\xe9;coffee\nna\xefve;naive\n"),
			encoding: "Windows-1252",
			rows:     []Row{{Line: 1, Term: "café", Translation: "coffee"}, {Line: 2, Term: "naïve", Translation: "naive"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// act
			table, err := Read(bytes.NewReader(tt.input))

			// assert
			require.NoError(t, err)
			assert.Equal(t, tt.encoding, table.Format.Encoding)
			assert.Equal(t, tt.rows, table.Rows)
		})
	}
}

func utf16le(s string) []byte {
	var res []byte
	for _, r := range s {
		res = append(res, byte(r), byte(r>>8))
	}
	return res
}

func utf16be(s string) []byte {
	var res []byte
	for _, r := range s {
		res = append(res, byte(r>>8), byte(r))
	}
	return res
}

func TestReadKeepsTheRowsAroundABrokenOne(t *testing.T) {
	// arrange
	input := "\"μπορώ\";\"боро\";\"мочь\"\n\"θέλω;\"тэло\";хотеть\n\"ξέρω\";\"ксэро\";\"знать\"\n"

	// act
	table, err := Read(strings.NewReader(input))

	// assert
	require.NoError(t, err)
	assert.Equal(t, []Row{
		{Line: 1, Term: "μπορώ", Transcription: "боро", Translation: "мочь"},
		{Line: 2, Term: "θέλω;тэло\"", Transcription: "хотеть", Problem: "broken quotes"},
		{Line: 3, Term: "ξέρω", Transcription: "ксэро", Translation: "знать"},
	}, table.Rows)
}

func TestReadKeepsTheRowAfterAnUnclosedQuote(t *testing.T) {
	// arrange
	input := "\"μπορώ\";\"боро\";\"мочь\"\n\"θέλω;тэло;хотеть\n\"ξέρω\";\"ксэро\";\"знать\"\n"

	// act
	table, err := Read(strings.NewReader(input))

	// assert
	require.NoError(t, err)
	assert.Equal(t, []Row{
		{Line: 1, Term: "μπορώ", Transcription: "боро", Translation: "мочь"},
		{Line: 2, Term: "θέλω;тэло;хотеть", Problem: "broken quotes"},
		{Line: 3, Term: "ξέρω", Transcription: "ксэро", Translation: "знать"},
	}, table.Rows)
}

func TestReadRefuses(t *testing.T) {
	tests := map[string]struct {
		input string
		err   error
	}{
		"no columns":                        {input: "just words\nmore words\n", err: ErrNoColumns},
		"binary data":                       {input: "\x00\x01\x02\x03\x04\x05\x06\x07", err: ErrEncoding},
		"bad UTF-8 after a byte order mark": {input: "\xEF\xBB\xBFa;\xff\n", err: ErrEncoding},
		"too many rows":                     {input: strings.Repeat("\"a\";\"\";\"b\"\n", MaxRows+1), err: ErrTooMany},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			// act
			_, err := Read(strings.NewReader(tt.input))

			// assert
			require.ErrorIs(t, err, tt.err)
		})
	}
}

func TestWriteIsStrict(t *testing.T) {
	// arrange
	rows := []Row{
		{Term: "μπορώ", Transcription: "боро", Translation: "мочь"},
		{Term: `say "hi"`, Translation: "привет", Examples: []Example{{Text: "a", Translation: "b"}, {Text: "c"}}},
	}
	var buf bytes.Buffer

	// act
	require.NoError(t, Write(&buf, rows))

	// assert
	assert.Equal(t, "\"μπορώ\";\"боро\";\"мочь\";\"\";\"\";\"\";\"\"\n"+
		"\"say \"\"hi\"\"\";\"\";\"привет\";\"a\";\"b\";\"c\";\"\"\n", buf.String())
}

func TestWriteThenReadGivesTheSameRows(t *testing.T) {
	// arrange
	data, err := os.ReadFile("../../testdata/csv/sample_el.csv")
	require.NoError(t, err)
	table, err := Read(bytes.NewReader(data))
	require.NoError(t, err)
	var buf bytes.Buffer

	// act
	require.NoError(t, Write(&buf, table.Rows))
	again, err := Read(&buf)

	// assert
	require.NoError(t, err)
	assert.Equal(t, table.Rows, again.Rows)
}

func TestReadGivesBackWhatWriteWrote(t *testing.T) {
	// arrange
	rows := []Row{
		{Line: 1, Term: "1960 — ο ΟΗΕ", Transcription: "1960 - о ОИЭ", Translation: "1960 – вступление в ООН",
			Examples: []Example{{Text: "x = y", Translation: "икс: игрек"}}},
		{Line: 2, Term: `say "hi" — hello = hi`, Translation: "a, b | c; d"},
		{Line: 3, Term: "run: go — walk", Transcription: "rʌn", Translation: "бежать"},
	}
	var buf bytes.Buffer
	require.NoError(t, Write(&buf, rows))

	// act
	table, err := Read(&buf)

	// assert
	require.NoError(t, err)
	assert.Equal(t, Table{Rows: rows, Format: Format{Encoding: "UTF-8", Separator: "semicolon"}}, table)
}

func FuzzRead(f *testing.F) {
	f.Add([]byte("\"a\";\"b\";\"c\"\n"))
	f.Add([]byte("a;b;c;d;e\r\n\"x\"\"y\";;z"))
	f.Add([]byte("#separator:tab\n#html:true\nx<b>\ty\n"))
	f.Add([]byte("a - b\nc — d"))
	f.Fuzz(func(t *testing.T, data []byte) {
		table, err := Read(bytes.NewReader(data))
		if err != nil {
			return
		}
		var buf bytes.Buffer
		require.NoError(t, Write(&buf, table.Rows))
	})
}
