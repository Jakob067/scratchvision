package motion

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

func TestDiff(t *testing.T) {
	got, err := diff(gray(2, 1, 10, 200), gray(2, 1, 30, 100))
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{20, -100}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDiffSubImage(t *testing.T) {
	img := gray(3, 2, 1, 2, 3, 4, 5, 6)
	sub := img.SubImage(image.Rect(1, 0, 3, 2)).(*image.Gray)
	got, err := diff(gray(2, 2), sub)
	if err != nil {
		t.Fatal(err)
	}
	if want := []int{2, 3, 5, 6}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDiffErrors(t *testing.T) {
	if _, err := diff(gray(2, 1), gray(1, 2)); err == nil {
		t.Error("size mismatch: want error")
	}
	if _, err := diff(gray(0, 0), gray(0, 0)); err == nil {
		t.Error("empty frame: want error")
	}
}
