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
			rows, err := Read(bytes.NewReader(data))

			// assert
			require.NoError(t, err)
			assert.Len(t, rows, strings.Count(string(data), "\n"))
			for _, row := range rows {
				assert.NotEmpty(t, row.Term)
			}
		})
	}
}

func TestReadIsLenient(t *testing.T) {
	// arrange
	input := "\xEF\xBB\xBF\"μπορώ\";\"боро\";\"мочь\";\"\";\"\"\r\nο πατέρας;о патэрас;отец;\"Ο \"\"πατέρας\"\" μου.\";Мой отец.\r\n\r\n\"θέλω\";\"\";\"хотеть\"\n"

	// act
	rows, err := Read(strings.NewReader(input))

	// assert
	require.NoError(t, err)
	assert.Equal(t, []Row{
		{Line: 1, Term: "μπορώ", Transcription: "боро", Translation: "мочь"},
		{Line: 2, Term: "ο πατέρας", Transcription: "о патэрас", Translation: "отец",
			Examples: []Example{{Text: `Ο "πατέρας" μου.`, Translation: "Мой отец."}}},
		{Line: 4, Term: "θέλω", Translation: "хотеть"},
	}, rows)
}

func TestReadRefusesOtherFormats(t *testing.T) {
	tests := map[string]string{
		"cp1251":          "\xcf\xf0\xe8\xe2\xe5\xf2;\xec\xe8\xf0\n",
		"comma separated": "\"apple\",\"ˈæpəl\",\"яблоко\"\n\"water\",\"\",\"вода\"\n",
		"tab separated":   "apple\tяблоко\n",
		"broken quoting":  "\"apple;\"x\"y;z\n",
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			// act
			_, err := Read(strings.NewReader(input))

			// assert
			require.ErrorIs(t, err, ErrFormat)
		})
	}
}

func TestReadLimits(t *testing.T) {
	// arrange
	many := strings.Repeat("\"a\";\"\";\"b\"\n", MaxRows+1)

	// act
	_, err := Read(strings.NewReader(many))

	// assert
	require.ErrorIs(t, err, ErrTooMany)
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
	rows, err := Read(bytes.NewReader(data))
	require.NoError(t, err)
	var buf bytes.Buffer

	// act
	require.NoError(t, Write(&buf, rows))
	again, err := Read(&buf)

	// assert
	require.NoError(t, err)
	assert.Equal(t, rows, again)
}

func FuzzRead(f *testing.F) {
	f.Add([]byte("\"a\";\"b\";\"c\"\n"))
	f.Add([]byte("a;b;c;d;e\r\n\"x\"\"y\";;z"))
	f.Fuzz(func(t *testing.T, data []byte) {
		rows, err := Read(bytes.NewReader(data))
		if err != nil {
			return
		}
		var buf bytes.Buffer
		require.NoError(t, Write(&buf, rows))
	})
}
