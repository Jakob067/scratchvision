package nn

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"deskwatch/internal/tensor"
)

const (
	gradStep = 1e-5 // how far each number is nudged
	gradTol  = 1e-6 // largest accepted difference, relative for values above 1
)

// gradCheck compares the gradients that backward computes with numeric
// estimates. Backpropagation is easy to get subtly wrong, and a wrong
// gradient does not crash anything: the network just learns badly. The
// numeric estimate is slow but simple enough to trust:
//
//	dL/dv ≈ (L(v+h) - L(v-h)) / 2h
//
// As loss it uses L = Σ out·w with fixed random weights w, so dL/dout = w
// and every output value matters.
func gradCheck(forward, backward func(*tensor.Tensor) *tensor.Tensor, params []Param, x *tensor.Tensor) error {
	rng := rand.New(rand.NewPCG(1, 2))
	w := randomTensor(rng, forward(x).Shape...)
	loss := func() float64 { return dot(forward(x).Data, w.Data) }

	for _, p := range params {
		p.Grad.Zero()
	}
	forward(x)
	dx := backward(w.Clone())

	if err := compare("input", x, dx, loss); err != nil {
		return err
	}
	for i, p := range params {
		if err := compare(fmt.Sprintf("param %d", i), p.Value, p.Grad, loss); err != nil {
			return err
		}
	}
	return nil
}

// compare nudges every number of v up and down and checks that the change
// in loss matches grad.
func compare(name string, v, grad *tensor.Tensor, loss func() float64) error {
	for i := range v.Data {
		orig := v.Data[i]
		v.Data[i] = orig + gradStep
		up := loss()
		v.Data[i] = orig - gradStep
		down := loss()
		v.Data[i] = orig
		numeric := (up - down) / (2 * gradStep)
		// Rounding makes the numeric estimate of an exact 0 come out as
		// about 1e-10, so small values are compared absolutely.
		if diff := math.Abs(numeric-grad.Data[i]) / math.Max(1, math.Abs(numeric)+math.Abs(grad.Data[i])); diff > gradTol {
			return fmt.Errorf("%s[%d]: backprop %.8g, numeric %.8g", name, i, grad.Data[i], numeric)
		}
	}
	return nil
}

func dot(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

// checkLayer runs gradCheck on a layer.
func checkLayer(t *testing.T, l Layer, x *tensor.Tensor) {
	t.Helper()
	if err := gradCheck(l.Forward, l.Backward, l.Params(), x); err != nil {
		t.Error(err)
	}
}

// randomTensor fills a tensor with values in ±[0.1, 1). Keeping away from 0
// matters for ReLU, whose slope jumps there: a nudge across the jump would
// make the numeric estimate meaningless.
func randomTensor(rng *rand.Rand, shape ...int) *tensor.Tensor {
	t := tensor.New(shape...)
	for i := range t.Data {
		v := 0.1 + 0.9*rng.Float64()
		if rng.IntN(2) == 0 {
			v = -v
		}
		t.Data[i] = v
	}
	return t
}

// randomize gives parameters random values, so that a check does not pass
// merely because every weight is 0.
func randomize(rng *rand.Rand, params []Param) {
	for _, p := range params {
		copy(p.Value.Data, randomTensor(rng, p.Value.Shape...).Data)
	}
}

// scale multiplies its input by one learnable number. It exists only to test
// gradCheck itself; wrong makes it forget a factor in Backward.
type scale struct {
	a     Param
	in    *tensor.Tensor
	wrong bool
}

func (s *scale) OutShape(in []int) ([]int, error) { return in, nil }
func (s *scale) Params() []Param                  { return []Param{s.a} }

func (s *scale) Forward(x *tensor.Tensor) *tensor.Tensor {
	s.in = x.Clone()
	out := x.Clone()
	for i := range out.Data {
		out.Data[i] *= s.a.Value.Data[0]
	}
	return out
}

func (s *scale) Backward(g *tensor.Tensor) *tensor.Tensor {
	dx := g.Clone()
	for i := range dx.Data {
		s.a.Grad.Data[0] += g.Data[i] * s.in.Data[i]
		if !s.wrong {
			dx.Data[i] *= s.a.Value.Data[0]
		}
	}
	return dx
}

func TestGradCheck(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for _, wrong := range []bool{false, true} {
		s := &scale{a: newParam(1), wrong: wrong}
		s.a.Value.Data[0] = 3
		err := gradCheck(s.Forward, s.Backward, s.Params(), randomTensor(rng, 5))
		if wrong && err == nil {
			t.Error("a wrong gradient passed the check")
		}
		if !wrong && err != nil {
			t.Errorf("a correct gradient failed the check: %v", err)
		}
	}
}
