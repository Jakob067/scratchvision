package dataset

import (
	"image"
	"os"
	"path/filepath"
	"testing"
)

func saveFrames(t *testing.T, root, label string, n int) {
	t.Helper()
	w, err := NewWriter(root, label)
	if err != nil {
		t.Fatal(err)
	}
	for range n {
		if _, err := w.Save(image.NewGray(image.Rect(0, 0, 4, 4))); err != nil {
			t.Fatal(err)
		}
	}
}

func TestList(t *testing.T) {
	root := t.TempDir()
	saveFrames(t, root, "person/yes", 2)
	saveFrames(t, root, "person/no", 3)
	saveFrames(t, root, "hand/yes", 1) // another task
	if err := os.WriteFile(filepath.Join(root, "person", "yes", "notes.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := List(root, "person")
	if err != nil {
		t.Fatal(err)
	}
	classes := map[int]int{}
	for _, s := range got {
		classes[s.Class]++
	}
	if len(got) != 5 || classes[Yes] != 2 || classes[No] != 3 {
		t.Errorf("got %d samples %v, want 2 yes and 3 no", len(got), classes)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].Path >= got[i].Path {
			t.Fatal("samples are not sorted by path")
		}
	}
}

func TestListMissing(t *testing.T) {
	got, err := List(t.TempDir(), "person")
	if err != nil || len(got) != 0 {
		t.Errorf("got %v, %v; want nothing", got, err)
	}
	if _, err := List(t.TempDir(), "../x"); err == nil {
		t.Error("bad task: want error")
	}
}
