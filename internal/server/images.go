package server

import (
	"bytes"
	"encoding/binary"
	"image/jpeg"
	"io"
	"net/http"
	"strconv"

	"github.com/aleksey925/recall/internal/store"
)

const (
	maxImageBytes = 512 << 10
	maxImageSide  = 1024
	mimeJPEG      = "image/jpeg"
	mimeWebP      = "image/webp"
)

func (wb *Web) apiUploadImage(w http.ResponseWriter, r *http.Request) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxImageBytes))
	if err != nil {
		fail(w, r, err)
		return
	}
	mime, err := checkImage(data)
	if err != nil {
		fail(w, r, err)
		return
	}
	var id int64
	err = wb.Store.Tx(r.Context(), func(tx *store.Tx) error {
		id, err = tx.CreateImage(currentUser(r), mime, data)
		return err
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, result{"image_id": id})
}

func checkImage(data []byte) (string, error) {
	var mime string
	var width, height int
	switch {
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return "", &store.ValidationError{Field: "image", Message: "is not a readable JPEG"}
		}
		mime, width, height = mimeJPEG, cfg.Width, cfg.Height
	case len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		var ok bool
		if width, height, ok = webpSize(data); !ok {
			return "", &store.ValidationError{Field: "image", Message: "is not a readable WebP"}
		}
		mime = mimeWebP
	default:
		return "", &store.ValidationError{Field: "image", Message: "must be JPEG or WebP"}
	}
	if width > maxImageSide || height > maxImageSide {
		return "", &store.ValidationError{Field: "image", Message: "is larger than 1024 px"}
	}
	return mime, nil
}

func webpSize(data []byte) (int, int, bool) {
	if len(data) < 30 {
		return 0, 0, false
	}
	chunk := data[12:]
	switch string(chunk[0:4]) {
	case "VP8 ":
		if chunk[11] != 0x9D || chunk[12] != 0x01 || chunk[13] != 0x2A {
			return 0, 0, false
		}
		return int(binary.LittleEndian.Uint16(chunk[14:16]) & 0x3FFF), int(binary.LittleEndian.Uint16(chunk[16:18]) & 0x3FFF), true
	case "VP8L":
		if chunk[8] != 0x2F {
			return 0, 0, false
		}
		bits := binary.LittleEndian.Uint32(chunk[9:13])
		return int(bits&0x3FFF) + 1, int((bits>>14)&0x3FFF) + 1, true
	case "VP8X":
		width := int(chunk[12]) | int(chunk[13])<<8 | int(chunk[14])<<16
		height := int(chunk[15]) | int(chunk[16])<<8 | int(chunk[17])<<16
		return width + 1, height + 1, true
	}
	return 0, 0, false
}

func (wb *Web) apiImage(w http.ResponseWriter, r *http.Request, id int64) {
	img, err := wb.Store.Image(r.Context(), currentUser(r), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", img.Mime)
	h.Set("Content-Length", strconv.Itoa(len(img.Data)))
	h.Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(img.Data)
}
