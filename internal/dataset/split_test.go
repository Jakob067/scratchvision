package dataset

import (
	"fmt"
	"slices"
	"testing"
)

func numbered(n int) []Sample {
	s := make([]Sample, n)
	for i := range s {
		s[i].Path = fmt.Sprint(i)
	}
	return s
}

func TestSplit(t *testing.T) {
	all := numbered(100)
	train, val := Split(all, 0.2, 1)
	if len(train) != 80 || len(val) != 20 {
		t.Fatalf("got %d/%d, want 80/20", len(train), len(val))
	}
	seen := map[string]bool{}
	for _, s := range append(slices.Clone(train), val...) {
		if seen[s.Path] {
			t.Fatalf("%s is in both sets", s.Path)
		}
		seen[s.Path] = true
	}
	if len(seen) != 100 {
		t.Errorf("%d distinct samples, want 100", len(seen))
	}
}

func TestSplitReproducible(t *testing.T) {
	all := numbered(50)
	_, a := Split(all, 0.2, 1)
	_, b := Split(all, 0.2, 1)
	_, c := Split(all, 0.2, 2)
	if !slices.Equal(a, b) {
		t.Error("same seed, different split")
	}
	if slices.Equal(a, c) {
		t.Error("different seeds, same split")
	}
	if all[0].Path != "0" {
		t.Error("Split reordered its input")
	}
}
