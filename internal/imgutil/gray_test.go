package imgutil

import (
	"image"
	"image/color"
	"testing"
)

// hidden hides the concrete type of an image, forcing the generic path.
type hidden struct{ image.Image }

func TestGrayYCbCrMatchesGeneric(t *testing.T) {
	full := image.NewYCbCr(image.Rect(0, 0, 8, 6), image.YCbCrSubsampleRatio420)
	for i := range full.Y {
		full.Y[i] = uint8(i * 5)
	}
	for i := range full.Cb {
		full.Cb[i], full.Cr[i] = 128, 128 // no colour
	}
	// A sub-image has bounds that do not start at (0, 0).
	img := full.SubImage(image.Rect(2, 1, 7, 5)).(*image.YCbCr)

	fast, slow := Gray(img), Gray(hidden{img})
	if fast.Bounds() != img.Bounds() {
		t.Fatalf("bounds %v, want %v", fast.Bounds(), img.Bounds())
	}
	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			f, s := fast.GrayAt(x, y).Y, slow.GrayAt(x, y).Y
			// The fast path must equal Y and stay within rounding of the
			// generic path.
			if d := int(f) - int(s); f != img.YCbCrAt(x, y).Y || d < -1 || d > 1 {
				t.Errorf("(%d,%d): fast %d, generic %d, Y %d", x, y, f, s, img.YCbCrAt(x, y).Y)
			}
		}
	}
}

func TestGrayRGBA(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{0, 255, 0, 255}) // pure green is fairly bright
	if got := Gray(img).GrayAt(0, 0).Y; got != 150 {
		t.Errorf("green: got %d, want 150", got)
	}
}
