package nn

import (
	"fmt"
	"slices"

	"deskwatch/internal/tensor"
)

// Dense connects every input to every output ("fully connected"):
//
//	out[o] = B[o] + Σ_i W[o, i] · x[i]
//
// At the end of a network it combines everything the earlier layers found
// into the final answer.
type Dense struct {
	W, B      Param // W has shape [out, in], B has shape [out]
	nIn, nOut int
	in        *tensor.Tensor // last input, for Backward
}

// NewDense returns a layer with nIn inputs and nOut outputs and all weights
// 0. HeInit gives them random start values.
func NewDense(nIn, nOut int) (*Dense, error) {
	if nIn <= 0 || nOut <= 0 {
		return nil, fmt.Errorf("nn: dense needs positive sizes, got %d -> %d", nIn, nOut)
	}
	return &Dense{W: newWeights(nIn, nOut, nIn), B: newParam(nOut), nIn: nIn, nOut: nOut}, nil
}

// OutShape accepts a flat input of nIn values.
func (d *Dense) OutShape(in []int) ([]int, error) {
	if !slices.Equal(in, []int{d.nIn}) {
		return nil, fmt.Errorf("dense wants input [%d], got %v", d.nIn, in)
	}
	return []int{d.nOut}, nil
}

// Forward computes the weighted sums.
func (d *Dense) Forward(x *tensor.Tensor) *tensor.Tensor {
	d.in = x
	out := tensor.New(d.nOut)
	w, b := d.W.Value.Data, d.B.Value.Data
	for o := range d.nOut {
		row := w[o*d.nIn:][:d.nIn]
		sum := b[o]
		for i, v := range x.Data {
			sum += row[i] * v
		}
		out.Data[o] = sum
	}
	return out
}

// Backward applies the chain rule. Since out[o] depends on W[o, i] through
// the factor x[i], and on x[i] through the factor W[o, i]:
//
//	dL/dW[o, i] = g[o] · x[i]
//	dL/dB[o]    = g[o]
//	dL/dx[i]    = Σ_o g[o] · W[o, i]
func (d *Dense) Backward(g *tensor.Tensor) *tensor.Tensor {
	dx := tensor.New(d.nIn)
	w, dw, db := d.W.Value.Data, d.W.Grad.Data, d.B.Grad.Data
	for o, gv := range g.Data {
		row, drow := w[o*d.nIn:][:d.nIn], dw[o*d.nIn:][:d.nIn]
		db[o] += gv
		for i, v := range d.in.Data {
			drow[i] += gv * v
			dx.Data[i] += gv * row[i]
		}
	}
	return dx
}

// Params returns the weights and the biases.
func (d *Dense) Params() []Param { return []Param{d.W, d.B} }

var _ Layer = (*Dense)(nil)

func (d *Dense) replica() Layer {
	return &Dense{W: d.W.share(), B: d.B.share(), nIn: d.nIn, nOut: d.nOut}
}
