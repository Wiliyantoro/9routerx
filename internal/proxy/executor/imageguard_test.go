// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

// onePixelPNG encodes a real 1x1 PNG so the positive case uses genuine bytes.
func onePixelPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestGuardImage(t *testing.T) {
	png := onePixelPNG(t)
	// A minimal GIF header + trailer is enough for DetectContentType.
	gif := []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;")
	// BMP magic ("BM") is not in the default allowlist.
	bmp := append([]byte("BM"), make([]byte, 40)...)

	t.Run("real png passes", func(t *testing.T) {
		mime, err := guardImage(png, nil)
		if err != nil {
			t.Fatalf("png rejected: %v", err)
		}
		if mime != "image/png" {
			t.Errorf("mime = %q, want image/png", mime)
		}
	})

	t.Run("gif passes", func(t *testing.T) {
		if _, err := guardImage(gif, nil); err != nil {
			t.Errorf("gif rejected: %v", err)
		}
	})

	t.Run("bmp is rejected with a clear error", func(t *testing.T) {
		mime, err := guardImage(bmp, nil)
		if err == nil {
			t.Fatal("bmp must be rejected")
		}
		if !strings.Contains(err.Error(), "image/bmp") {
			t.Errorf("error should name the sniffed type, got: %v", err)
		}
		if mime != "image/bmp" {
			t.Errorf("returned mime = %q, want image/bmp", mime)
		}
	})

	t.Run("empty is rejected", func(t *testing.T) {
		if _, err := guardImage(nil, nil); err == nil {
			t.Fatal("empty must be rejected")
		}
	})

	t.Run("custom allowlist is honored", func(t *testing.T) {
		// A caller that only accepts png rejects a gif.
		if _, err := guardImage(gif, []string{"image/png"}); err == nil {
			t.Error("gif must be rejected under a png-only allowlist")
		}
	})
}
