package imgutil

import (
	"image"
	"slices"
	"testing"
)

func gray(w, h int, pix ...uint8) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, w, h))
	copy(img.Pix, pix)
	return img
}

func resize(t *testing.T, src *image.Gray, w, h int) *image.Gray {
	t.Helper()
	dst, err := Resize(src, w, h)
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func TestResizeAverages(t *testing.T) {
	src := gray(4, 2,
		0, 10, 100, 101,
		20, 30, 102, 103)
	if got, want := resize(t, src, 2, 1).Pix, []uint8{15, 102}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestResizeCheckerboard(t *testing.T) {
	// Picking single pixels would give pure black or white; the mean is grey.
	src := gray(2, 2, 0, 255, 255, 0)
	if got := resize(t, src, 1, 1).Pix[0]; got != 128 {
		t.Errorf("got %d, want 128", got)
	}
}

func TestResizeSubImage(t *testing.T) {
	src := gray(3, 2, 99, 1, 3, 99, 5, 7)
	sub := src.SubImage(image.Rect(1, 0, 3, 2)).(*image.Gray) // 1 3 / 5 7
	if got := resize(t, sub, 1, 1).Pix[0]; got != 4 {
		t.Errorf("got %d, want 4", got)
	}
}

func TestResizeUnevenRatio(t *testing.T) {
	// 480 to 320 columns: each output pixel covers one or two source pixels,
	// and a flat image must stay flat.
	src := image.NewGray(image.Rect(0, 0, 480, 270))
	for i := range src.Pix {
		src.Pix[i] = 77
	}
	for _, v := range resize(t, src, 320, 180).Pix {
		if v != 77 {
			t.Fatalf("got %d, want 77", v)
		}
	}
}

func TestResizeErrors(t *testing.T) {
	if _, err := Resize(gray(0, 0), 1, 1); err == nil {
		t.Error("empty image: want error")
	}
	if _, err := Resize(gray(1, 1), 0, 1); err == nil {
		t.Error("zero size: want error")
	}
}
