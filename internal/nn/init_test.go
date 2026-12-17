package nn

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"
)

func heDense(t *testing.T, seed uint64) *Dense {
	t.Helper()
	d, err := NewDense(1000, 50)
	if err != nil {
		t.Fatal(err)
	}
	HeInit(d.Params(), rand.New(rand.NewPCG(seed, seed)))
	return d
}

func TestHeInitScale(t *testing.T) {
	d := heDense(t, 1)
	var sum, sq float64
	for _, v := range d.W.Value.Data {
		sum += v
		sq += v * v
	}
	n := float64(len(d.W.Value.Data))
	mean, std := sum/n, math.Sqrt(sq/n-(sum/n)*(sum/n))
	if want := math.Sqrt(2.0 / 1000); math.Abs(std-want) > 0.05*want || math.Abs(mean) > 0.05*want {
		t.Errorf("mean %.4f, std %.4f; want 0, %.4f", mean, std, want)
	}
	for _, v := range d.B.Value.Data {
		if v != 0 {
			t.Fatal("bias is not 0")
		}
	}
}

func TestHeInitReproducible(t *testing.T) {
	a, b, c := heDense(t, 1), heDense(t, 1), heDense(t, 2)
	if !slices.Equal(a.W.Value.Data, b.W.Value.Data) {
		t.Error("same seed gave different weights")
	}
	if slices.Equal(a.W.Value.Data, c.W.Value.Data) {
		t.Error("different seeds gave the same weights")
	}
}

func TestConvFanIn(t *testing.T) {
	c, err := NewConv2D(8, 16, 3, 1)
	if err != nil {
		t.Fatal(err)
	}
	if c.W.FanIn != 8*3*3 || c.B.FanIn != 0 {
		t.Errorf("fan-in W %d, B %d; want 72, 0", c.W.FanIn, c.B.FanIn)
	}
}
