package motion

import (
	"slices"
	"testing"
)

func TestRemoveShift(t *testing.T) {
	d := []int{40, 40, 40, 40, 150}
	removeShift(d)
	if want := []int{0, 0, 0, 0, 110}; !slices.Equal(d, want) {
		t.Errorf("got %v, want %v", d, want)
	}
}

func TestDetectorIgnoresBrightnessChange(t *testing.T) {
	d := newDetector(t)
	update(t, d, scene(0, 0))
	brighter := scene(0, 0)
	for i := range brighter.Pix {
		brighter.Pix[i] += 30
	}
	if r := update(t, d, brighter); r.Moving {
		t.Errorf("lighting change reported as motion: %+v", r)
	}
}
