package nn

import (
	"math/rand/v2"
	"slices"
	"testing"

	"deskwatch/internal/tensor"
)

func newPool(t *testing.T, size int) *MaxPool {
	t.Helper()
	m, err := NewMaxPool(size)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestMaxPoolForward(t *testing.T) {
	x := tensor.New(1, 4, 4)
	for i := range x.Data {
		x.Data[i] = float64(i + 1) // 1..16, row by row
	}
	out := newPool(t, 2).Forward(x)
	if want := []float64{6, 8, 14, 16}; !slices.Equal(out.Data, want) {
		t.Errorf("got %v, want %v", out.Data, want)
	}
}

func TestMaxPoolGradients(t *testing.T) {
	// Values far apart: if two were nearly equal, a nudge could swap the
	// maximum and the numeric estimate would mean nothing.
	rng := rand.New(rand.NewPCG(5, 5))
	x := tensor.New(2, 4, 6)
	for i, p := range rng.Perm(len(x.Data)) {
		x.Data[i] = float64(p) * 0.1
	}
	checkLayer(t, newPool(t, 2), x)
}

func TestMaxPoolShapes(t *testing.T) {
	m := newPool(t, 2)
	if out, err := m.OutShape([]int{8, 64, 32}); err != nil || !slices.Equal(out, []int{8, 32, 16}) {
		t.Errorf("got %v, %v; want [8 32 16]", out, err)
	}
	if _, err := m.OutShape([]int{8, 5, 4}); err == nil {
		t.Error("odd height: want error")
	}
	if _, err := NewMaxPool(0); err == nil {
		t.Error("size 0: want error")
	}
}
