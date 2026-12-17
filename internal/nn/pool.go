package nn

import (
	"fmt"

	"deskwatch/internal/tensor"
)

// MaxPool keeps the largest value of every size×size block of each channel.
// With size 2 it halves width and height: later layers have less to compute,
// each of their filters covers a larger part of the image, and a feature
// that moves by a pixel still lands in the same block.
type MaxPool struct {
	size    int
	inShape []int
	argmax  []int // for every output, the index in the input of its maximum
}

// NewMaxPool returns a pooling layer for size×size blocks.
func NewMaxPool(size int) (*MaxPool, error) {
	if size <= 0 {
		return nil, fmt.Errorf("nn: pool size must be positive, got %d", size)
	}
	return &MaxPool{size: size}, nil
}

// OutShape accepts [C, H, W] with H and W divisible by the block size.
func (m *MaxPool) OutShape(in []int) ([]int, error) {
	if len(in) != 3 || in[1]%m.size != 0 || in[2]%m.size != 0 {
		return nil, fmt.Errorf("pool %d wants [C H W] with H and W divisible by %d, got %v", m.size, m.size, in)
	}
	return []int{in[0], in[1] / m.size, in[2] / m.size}, nil
}

// Forward takes the maximum of each block and remembers where it was.
func (m *MaxPool) Forward(x *tensor.Tensor) *tensor.Tensor {
	C, H, W, S := x.Shape[0], x.Shape[1], x.Shape[2], m.size
	OH, OW := H/S, W/S
	m.inShape = x.Shape
	out := tensor.New(C, OH, OW)
	m.argmax = make([]int, len(out.Data))
	for ch := range C {
		for oy := range OH {
			for ox := range OW {
				best := (ch*H+oy*S)*W + ox*S // top left of the block
				for dy := range S {
					for dx := range S {
						if i := (ch*H+oy*S+dy)*W + ox*S + dx; x.Data[i] > x.Data[best] {
							best = i
						}
					}
				}
				o := (ch*OH+oy)*OW + ox
				out.Data[o] = x.Data[best]
				m.argmax[o] = best
			}
		}
	}
	return out
}

// Backward routes each gradient to the input that was the maximum. The
// other inputs did not affect the output, so their gradient is 0.
func (m *MaxPool) Backward(g *tensor.Tensor) *tensor.Tensor {
	dx := tensor.New(m.inShape...)
	for o, i := range m.argmax {
		dx.Data[i] += g.Data[o]
	}
	return dx
}

// Params is empty: pooling learns nothing.
func (m *MaxPool) Params() []Param { return nil }

var _ Layer = (*MaxPool)(nil)

func (m *MaxPool) replica() Layer { return &MaxPool{size: m.size} }
