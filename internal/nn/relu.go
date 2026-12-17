package nn

import "deskwatch/internal/tensor"

// ReLU sets negative values to 0 and keeps positive ones:
//
//	out = max(0, x)
//
// Without such a bend, a stack of layers would collapse into one linear
// function, however deep it is, and could not learn anything a single layer
// cannot.
type ReLU struct {
	in *tensor.Tensor
}

// OutShape keeps the shape.
func (r *ReLU) OutShape(in []int) ([]int, error) { return in, nil }

// Forward clips negative values.
func (r *ReLU) Forward(x *tensor.Tensor) *tensor.Tensor {
	r.in = x
	out := x.Clone()
	for i, v := range out.Data {
		out.Data[i] = max(0, v)
	}
	return out
}

// Backward passes the gradient where the input was positive (slope 1) and
// blocks it where it was negative (slope 0).
func (r *ReLU) Backward(g *tensor.Tensor) *tensor.Tensor {
	dx := g.Clone()
	for i, v := range r.in.Data {
		if v <= 0 {
			dx.Data[i] = 0
		}
	}
	return dx
}

// Params is empty: ReLU learns nothing.
func (r *ReLU) Params() []Param { return nil }

var _ Layer = (*ReLU)(nil)

func (r *ReLU) replica() Layer { return new(ReLU) }
