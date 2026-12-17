package nn

import (
	"math/rand/v2"
	"slices"
	"testing"

	"deskwatch/internal/tensor"
)

// image3x3 is one channel holding 1 to 9.
func image3x3() *tensor.Tensor {
	x := tensor.New(1, 3, 3)
	for i := range x.Data {
		x.Data[i] = float64(i + 1)
	}
	return x
}

func TestConvForward(t *testing.T) {
	c, err := NewConv2D(1, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	copy(c.W.Value.Data, []float64{1, 1, 1, 1}) // sums each 2x2 block
	out := c.Forward(image3x3())
	// 1+2+4+5, 2+3+5+6, 4+5+7+8, 5+6+8+9
	if want := []float64{12, 16, 24, 28}; !slices.Equal(out.Data, want) || !slices.Equal(out.Shape, []int{1, 2, 2}) {
		t.Errorf("got %v %v, want [1 2 2] %v", out.Shape, out.Data, want)
	}
}

func TestConvShapes(t *testing.T) {
	c, err := NewConv2D(3, 8, 3)
	if err != nil {
		t.Fatal(err)
	}
	if out, err := c.OutShape([]int{3, 10, 12}); err != nil || !slices.Equal(out, []int{8, 8, 10}) {
		t.Errorf("got %v, %v; want [8 8 10]", out, err)
	}
	for _, in := range [][]int{{1, 10, 10}, {3, 2, 10}, {3, 10}} {
		if _, err := c.OutShape(in); err == nil {
			t.Errorf("%v: want error", in)
		}
	}
}

func TestConvGradients(t *testing.T) {
	rng := rand.New(rand.NewPCG(4, 4))
	c, err := NewConv2D(2, 3, 3)
	if err != nil {
		t.Fatal(err)
	}
	randomize(rng, c.Params())
	checkLayer(t, c, randomTensor(rng, 2, 5, 6))
}
