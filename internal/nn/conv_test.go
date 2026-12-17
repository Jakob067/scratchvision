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
	c, err := NewConv2D(1, 1, 2, 0)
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
	c, err := NewConv2D(3, 8, 3, 0)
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
	for _, pad := range []int{0, 1, 2} {
		c, err := NewConv2D(2, 3, 3, pad)
		if err != nil {
			t.Fatal(err)
		}
		randomize(rng, c.Params())
		checkLayer(t, c, randomTensor(rng, 2, 5, 6))
	}
}

func TestConvPadding(t *testing.T) {
	c, err := NewConv2D(1, 1, 3, 1)
	if err != nil {
		t.Fatal(err)
	}
	for i := range c.W.Value.Data {
		c.W.Value.Data[i] = 1 // sums each 3x3 block
	}
	out := c.Forward(image3x3())
	if !slices.Equal(out.Shape, []int{1, 3, 3}) {
		t.Fatalf("shape %v, want [1 3 3]: padding 1 keeps the size", out.Shape)
	}
	// The centre sees all nine pixels, a corner only four of them.
	if centre, corner := out.At(0, 1, 1), out.At(0, 0, 0); centre != 45 || corner != 12 {
		t.Errorf("centre %v, corner %v; want 45, 12", centre, corner)
	}
	if out, err := c.OutShape([]int{1, 64, 64}); err != nil || !slices.Equal(out, []int{1, 64, 64}) {
		t.Errorf("OutShape: got %v, %v", out, err)
	}
	if _, err := NewConv2D(1, 1, 3, -1); err == nil {
		t.Error("negative padding: want error")
	}
}
