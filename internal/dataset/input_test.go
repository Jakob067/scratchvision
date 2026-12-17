package dataset

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLoad(t *testing.T) {
	// A 320x180 frame, black on the left half and white on the right.
	img := image.NewGray(image.Rect(0, 0, 320, 180))
	for y := range 180 {
		for x := 160; x < 320; x++ {
			img.SetGray(x, y, color.Gray{255})
		}
	}
	path := filepath.Join(t.TempDir(), "frame.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()

	x, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(x.Shape, []int{1, InputHeight, InputWidth}) {
		t.Fatalf("shape %v, want [1 %d %d]", x.Shape, InputHeight, InputWidth)
	}
	if left, right := x.At(0, 20, 0), x.At(0, 20, InputWidth-1); left != -0.5 || right != 0.5 {
		t.Errorf("left %v, right %v; want -0.5, 0.5", left, right)
	}
}

func TestLoadColour(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 320, 180))
	path := filepath.Join(t.TempDir(), "colour.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	f.Close()
	if _, err := Load(path); err != nil {
		t.Error(err)
	}
}

func TestLoadMissing(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "missing.png")); err == nil {
		t.Error("want error")
	}
}
