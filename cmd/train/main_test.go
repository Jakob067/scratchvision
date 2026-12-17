package main

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"

	"deskwatch/internal/dataset"
	"deskwatch/internal/model"
)

// writeFrames stores n frames per class: bright for yes, dark for no.
func writeFrames(t *testing.T, root string, n int) {
	t.Helper()
	for label, v := range map[string]uint8{"person/yes": 200, "person/no": 50} {
		w, err := dataset.NewWriter(root, label)
		if err != nil {
			t.Fatal(err)
		}
		for range n {
			img := image.NewGray(image.Rect(0, 0, 320, 180))
			for i := range img.Pix {
				img.Pix[i] = v
			}
			img.SetGray(0, 0, color.Gray{128})
			if _, err := w.Save(img); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestRun(t *testing.T) {
	root := t.TempDir()
	writeFrames(t, root, 10)
	o := defaults()
	o.roots = []string{root, filepath.Join(root, "missing")}
	o.epochs = 2
	o.out = filepath.Join(t.TempDir(), "person.model")

	if err := run(o); err != nil {
		t.Fatal(err)
	}
	if _, err := model.Load(o.out); err != nil {
		t.Errorf("saved model does not load: %v", err)
	}
}

func TestRunWithoutFrames(t *testing.T) {
	o := defaults()
	o.roots = []string{t.TempDir()}
	if err := run(o); err == nil {
		t.Error("want error")
	}
}
