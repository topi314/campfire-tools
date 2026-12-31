package webapi

import (
	"image"
	"image/color"
	"testing"
)

func TestRoundLogo(t *testing.T) {
	// A wide picture, like Campfire answers with.
	src := image.NewRGBA(image.Rect(0, 0, 455, 256))
	for y := range 256 {
		for x := range 455 {
			src.Set(x, y, color.RGBA{R: 255, A: 255})
		}
	}

	logo := roundLogo(src, 128)
	if b := logo.Bounds(); b.Dx() != 128 || b.Dy() != 128 {
		t.Fatalf("size = %v, want 128x128", b)
	}
	if _, _, _, a := logo.At(0, 0).RGBA(); a != 0 {
		t.Errorf("corner alpha = %d, want transparent", a)
	}
	if r, _, _, a := logo.At(64, 64).RGBA(); a != 0xffff || r != 0xffff {
		t.Errorf("middle = %v, want the picture", logo.At(64, 64))
	}
}
