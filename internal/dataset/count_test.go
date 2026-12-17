package dataset

import (
	"image"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

func TestCount(t *testing.T) {
	root := t.TempDir()
	for label, n := range map[string]int{"person/yes": 2, "person/no": 1} {
		w, err := NewWriter(root, label)
		if err != nil {
			t.Fatal(err)
		}
		for range n {
			if _, err := w.Save(image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Files that are not PNG images are ignored.
	if err := os.WriteFile(filepath.Join(root, "person", "notes.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := Count(root)
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]int{"person/yes": 2, "person/no": 1}; !maps.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestCountMissingRoot(t *testing.T) {
	got, err := Count(filepath.Join(t.TempDir(), "missing"))
	if err != nil || len(got) != 0 {
		t.Errorf("got %v, %v; want empty, nil", got, err)
	}
}
