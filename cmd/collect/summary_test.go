package main

import (
	"image"
	"strings"
	"testing"

	"deskwatch/internal/dataset"
)

func TestSummary(t *testing.T) {
	root := t.TempDir()
	for _, label := range []string{"person/yes", "person/yes", "person/no"} {
		w, err := dataset.NewWriter(root, label)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Save(image.NewGray(image.Rect(0, 0, 1, 1))); err != nil {
			t.Fatal(err)
		}
	}
	var out strings.Builder
	if err := summary(&out, root); err != nil {
		t.Fatal(err)
	}
	want := "Frames in " + root + ":\n" +
		"  person/no        1\n" +
		"  person/yes       2\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
