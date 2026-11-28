package csvio

import (
	"bytes"
	"encoding/binary"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

var (
	bom8    = []byte{0xEF, 0xBB, 0xBF}
	bom16le = []byte{0xFF, 0xFE}
	bom16be = []byte{0xFE, 0xFF}
)

const (
	encodingUTF8    = "UTF-8"
	encodingUTF16   = "UTF-16"
	encodingWin1251 = "Windows-1251"
	encodingWin1252 = "Windows-1252"
)

func decode(data []byte) (text, encoding string, err error) {
	switch {
	case bytes.HasPrefix(data, bom8):
		text, encoding = string(data[len(bom8):]), encodingUTF8
		if !utf8.ValidString(text) {
			return "", "", ErrEncoding
		}
	case bytes.HasPrefix(data, bom16le):
		text, encoding = utf16Text(data[len(bom16le):], binary.LittleEndian), encodingUTF16
	case bytes.HasPrefix(data, bom16be):
		text, encoding = utf16Text(data[len(bom16be):], binary.BigEndian), encodingUTF16
	case looksUTF16(data):
		text, encoding = utf16Text(data, utf16Order(data)), encodingUTF16
	case utf8.Valid(data):
		text, encoding = string(data), encodingUTF8
	default:
		text, encoding, err = singleByte(data)
		if err != nil {
			return "", "", err
		}
	}
	if !plainText(text) {
		return "", "", ErrEncoding
	}
	return text, encoding, nil
}

func looksUTF16(data []byte) bool {
	return len(data) >= 4 && bytes.Count(data, []byte{0})*4 > len(data)
}

func utf16Order(data []byte) binary.ByteOrder {
	odd := 0
	for i := 1; i < len(data); i += 2 {
		if data[i] == 0 {
			odd++
		}
	}
	if odd*2 > len(data)/2 {
		return binary.LittleEndian
	}
	return binary.BigEndian
}

func utf16Text(data []byte, order binary.ByteOrder) string {
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = order.Uint16(data[2*i:])
	}
	return string(utf16.Decode(units))
}

func singleByte(data []byte) (text, encoding string, err error) {
	table, encoding := charmap.Windows1252, encodingWin1252
	if cyrillicLike(data) {
		table, encoding = charmap.Windows1251, encodingWin1251
	}
	text, err = table.NewDecoder().String(string(data))
	if err != nil || strings.ContainsRune(text, utf8.RuneError) {
		return "", "", ErrEncoding
	}
	return text, encoding, nil
}

func cyrillicLike(data []byte) bool {
	cyrillic, latin := 0, 0
	for i, b := range data {
		if b < 0xC0 && b != 0xA8 && b != 0xB8 {
			continue
		}
		if (i > 0 && asciiLetter(data[i-1])) || (i+1 < len(data) && asciiLetter(data[i+1])) {
			latin++
		} else {
			cyrillic++
		}
	}
	return cyrillic > latin
}

func asciiLetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func plainText(text string) bool {
	for _, r := range text {
		if r == utf8.RuneError || (unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r') {
			return false
		}
	}
	return true
}
