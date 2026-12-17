package dataset

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWriterSave(t *testing.T) {
	root := t.TempDir()
	w, err := NewWriter(root, "person/yes")
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewGray(image.Rect(0, 0, 3, 2))
	copy(img.Pix, []byte{1, 2, 3, 4, 5, 6})

	path, err := w.Save(img)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := filepath.Dir(path), filepath.Join(root, "person", "yes"); got != want {
		t.Errorf("saved in %s, want %s", got, want)
	}

	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoded, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	g, ok := decoded.(*image.Gray)
	if !ok || !slices.Equal(g.Pix, img.Pix) {
		t.Errorf("read back %v, want %v", decoded, img.Pix)
	}
}

func TestNewWriterRejectsBadLabel(t *testing.T) {
	if _, err := NewWriter(t.TempDir(), "../x"); err == nil {
		t.Error("want error")
	}
}
