package nn

import (
	"math/rand/v2"
	"slices"
	"testing"

	"deskwatch/internal/tensor"
)

func TestReLUForward(t *testing.T) {
	x := tensor.New(4)
	copy(x.Data, []float64{-2, -0.5, 0, 3})
	if got, want := new(ReLU).Forward(x).Data, []float64{0, 0, 0, 3}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestReLUGradients(t *testing.T) {
	rng := rand.New(rand.NewPCG(2, 2))
	checkLayer(t, new(ReLU), randomTensor(rng, 2, 3, 3))
}
