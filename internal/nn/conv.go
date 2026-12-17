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
// Padding surrounds the image with pad rows and columns of zeros. Without
// it every 3×3 filter shrinks the image by 2 pixels and looks at border
// pixels less often than at the centre; with pad 1 it keeps the size.
//
// Input has shape [inC, H, W], output [outC, H+2·pad-k+1, W+2·pad-k+1]: one
// channel per filter.
type Conv2D struct {
	W, B      Param // W has shape [outC, inC, k, k], B has shape [outC]
	inC, outC int
	k, pad    int
	in        *tensor.Tensor
}

// NewConv2D returns outC filters of size k×k over inC channels, all weights
// 0, with pad zeros around the input. HeInit gives them random start values.
func NewConv2D(inC, outC, k, pad int) (*Conv2D, error) {
	if inC <= 0 || outC <= 0 || k <= 0 || pad < 0 {
		return nil, fmt.Errorf("nn: conv needs positive sizes, got %d -> %d channels, kernel %d, padding %d", inC, outC, k, pad)
	}
	return &Conv2D{W: newWeights(inC*k*k, outC, inC, k, k), B: newParam(outC), inC: inC, outC: outC, k: k, pad: pad}, nil
}

// OutShape accepts [inC, H, W] with room for at least one filter position.
func (c *Conv2D) OutShape(in []int) ([]int, error) {
	if len(in) != 3 || in[0] != c.inC {
		return nil, fmt.Errorf("conv wants input [%d H W], got %v", c.inC, in)
	}
	oh, ow := in[1]+2*c.pad-c.k+1, in[2]+2*c.pad-c.k+1
	if oh <= 0 || ow <= 0 {
		return nil, fmt.Errorf("conv kernel %d does not fit input %v", c.k, in)
	}
	return []int{c.outC, oh, ow}, nil
}

// Forward computes every filter at every position.
func (c *Conv2D) Forward(x *tensor.Tensor) *tensor.Tensor {
	c.in = x
	H, W, K, P := x.Shape[1], x.Shape[2], c.k, c.pad
	OH, OW := H+2*P-K+1, W+2*P-K+1
	out := tensor.New(c.outC, OH, OW)
	w, b := c.W.Value.Data, c.B.Value.Data
	for f := range c.outC {
		for oy := range OH {
			for ox := range OW {
				sum := b[f]
				for ch := range c.inC {
					for ky := range K {
						iy := oy + ky - P
						if iy < 0 || iy >= H {
							continue // a padding row: zeros add nothing
						}
						for kx := range K {
							ix := ox + kx - P
							if ix < 0 || ix >= W {
								continue
							}
							sum += w[((f*c.inC+ch)*K+ky)*K+kx] * x.Data[(ch*H+iy)*W+ix]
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
	H, W, K, P := x.Shape[1], x.Shape[2], c.k, c.pad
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
						iy := oy + ky - P
						if iy < 0 || iy >= H {
							continue
						}
						for kx := range K {
							ix := ox + kx - P
							if ix < 0 || ix >= W {
								continue
							}
							wi := ((f*c.inC+ch)*K+ky)*K + kx
							xi := (ch*H+iy)*W + ix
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

func (c *Conv2D) replica() Layer {
	return &Conv2D{W: c.W.share(), B: c.B.share(), inC: c.inC, outC: c.outC, k: c.k, pad: c.pad}
}
