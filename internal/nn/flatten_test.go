package nn

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestFlatten(t *testing.T) {
	rng := rand.New(rand.NewPCG(6, 6))
	x := randomTensor(rng, 2, 3, 4)
	f := new(Flatten)
	out := f.Forward(x)
	if !slices.Equal(out.Shape, []int{24}) || !slices.Equal(out.Data, x.Data) {
		t.Errorf("got shape %v, want [24] with the same values", out.Shape)
	}
	if back := f.Backward(out); !slices.Equal(back.Shape, x.Shape) {
		t.Errorf("backward shape %v, want %v", back.Shape, x.Shape)
	}
	checkLayer(t, f, x)
}
