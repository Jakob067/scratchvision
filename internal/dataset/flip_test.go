package dataset

import (
	"slices"
	"testing"

	"deskwatch/internal/tensor"
)

func TestFlip(t *testing.T) {
	x := tensor.New(1, 2, 3)
	copy(x.Data, []float64{1, 2, 3, 4, 5, 6})
	if got, want := Flip(x).Data, []float64{3, 2, 1, 6, 5, 4}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if x.Data[0] != 1 {
		t.Error("Flip changed its input")
	}
}
