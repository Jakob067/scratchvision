package nn

import (
	"math/rand/v2"
	"slices"
	"testing"

	"deskwatch/internal/tensor"
)

func TestDenseForward(t *testing.T) {
	d, err := NewDense(2, 3)
	if err != nil {
		t.Fatal(err)
	}
	copy(d.W.Value.Data, []float64{1, 2, 3, 4, 5, 6})
	copy(d.B.Value.Data, []float64{0.5, 0, -1})
	x := tensor.New(2)
	copy(x.Data, []float64{1, -1})
	// 1-2+0.5, 3-4+0, 5-6-1
	if got, want := d.Forward(x).Data, []float64{-0.5, -1, -2}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestDenseShapes(t *testing.T) {
	if _, err := NewDense(0, 1); err == nil {
		t.Error("zero inputs: want error")
	}
	d, err := NewDense(4, 2)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := d.OutShape([]int{4}); err != nil || !slices.Equal(out, []int{2}) {
		t.Errorf("[4]: got %v, %v", out, err)
	}
	if _, err := d.OutShape([]int{2, 2}); err == nil {
		t.Error("[2 2]: want error")
	}
}

func TestDenseGradients(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 1))
	d, err := NewDense(4, 3)
	if err != nil {
		t.Fatal(err)
	}
	randomize(rng, d.Params())
	checkLayer(t, d, randomTensor(rng, 4))
}
