package nn

import (
	"fmt"

	"deskwatch/internal/tensor"
)

// Conv2D slides small filters over an image. Each filter is a k×k grid of
// weights per input channel; at every position it multiplies the pixels
// below it with its weights and adds them up. A filter whose weights form,
// say, a vertical edge responds strongly wherever the image has one.
//
// Because one filter is used at every position, it finds an edge on the left
// as well as on the right, with far fewer weights than a Dense layer over all
// pixels would need. The network learns the filter weights itself.
//
// Input has shape [inC, H, W], output [outC, H-k+1, W-k+1]: one channel per
// filter.
type Conv2D struct {
	W, B      Param // W has shape [outC, inC, k, k], B has shape [outC]
	inC, outC int
	k         int
	in        *tensor.Tensor
}

// NewConv2D returns outC filters of size k×k over inC channels, all weights 0.
func NewConv2D(inC, outC, k int) (*Conv2D, error) {
	if inC <= 0 || outC <= 0 || k <= 0 {
		return nil, fmt.Errorf("nn: conv needs positive sizes, got %d -> %d channels, kernel %d", inC, outC, k)
	}
	return &Conv2D{W: newParam(outC, inC, k, k), B: newParam(outC), inC: inC, outC: outC, k: k}, nil
}

// OutShape accepts [inC, H, W] with room for at least one filter position.
func (c *Conv2D) OutShape(in []int) ([]int, error) {
	if len(in) != 3 || in[0] != c.inC {
		return nil, fmt.Errorf("conv wants input [%d H W], got %v", c.inC, in)
	}
	oh, ow := in[1]-c.k+1, in[2]-c.k+1
	if oh <= 0 || ow <= 0 {
		return nil, fmt.Errorf("conv kernel %d does not fit input %v", c.k, in)
	}
	return []int{c.outC, oh, ow}, nil
}

// Forward computes every filter at every position.
func (c *Conv2D) Forward(x *tensor.Tensor) *tensor.Tensor {
	c.in = x
	H, W, K := x.Shape[1], x.Shape[2], c.k
	OH, OW := H-K+1, W-K+1
	out := tensor.New(c.outC, OH, OW)
	w, b := c.W.Value.Data, c.B.Value.Data
	for f := range c.outC {
		for oy := range OH {
			for ox := range OW {
				sum := b[f]
				for ch := range c.inC {
					for ky := range K {
						for kx := range K {
							sum += w[((f*c.inC+ch)*K+ky)*K+kx] * x.Data[(ch*H+oy+ky)*W+ox+kx]
						}
					}
				}
				out.Data[(f*OH+oy)*OW+ox] = sum
			}
		}
	}
	return out
}

// Backward applies the chain rule to every product w·x that Forward added
// up: each one passes the gradient of its output to w (times x) and to x
// (times w). A weight is used at every position, so its gradient is the sum
// over all positions.
func (c *Conv2D) Backward(g *tensor.Tensor) *tensor.Tensor {
	x := c.in
	H, W, K := x.Shape[1], x.Shape[2], c.k
	OH, OW := g.Shape[1], g.Shape[2]
	dx := tensor.New(x.Shape...)
	w, dw, db := c.W.Value.Data, c.W.Grad.Data, c.B.Grad.Data
	for f := range c.outC {
		for oy := range OH {
			for ox := range OW {
				gv := g.Data[(f*OH+oy)*OW+ox]
				db[f] += gv
				for ch := range c.inC {
					for ky := range K {
						for kx := range K {
							wi := ((f*c.inC+ch)*K+ky)*K + kx
							xi := (ch*H+oy+ky)*W + ox + kx
							dw[wi] += gv * x.Data[xi]
							dx.Data[xi] += gv * w[wi]
						}
					}
				}
			}
		}
	}
	return dx
}

// Params returns the filter weights and the biases.
func (c *Conv2D) Params() []Param { return []Param{c.W, c.B} }

var _ Layer = (*Conv2D)(nil)
