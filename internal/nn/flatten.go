package nn

import "deskwatch/internal/tensor"

// Flatten turns an image-shaped tensor such as [32, 8, 8] into a flat list of
// 2048 values, which is what Dense takes. The numbers stay where they are;
// only the shape changes.
type Flatten struct {
	inShape []int
}

// OutShape returns one dimension holding every element.
func (f *Flatten) OutShape(in []int) ([]int, error) {
	return []int{tensor.Size(in)}, nil
}

// Forward reshapes to one dimension.
func (f *Flatten) Forward(x *tensor.Tensor) *tensor.Tensor {
	f.inShape = x.Shape
	out := x.Clone()
	out.Shape = []int{len(x.Data)}
	return out
}

// Backward gives the gradient its original shape back.
func (f *Flatten) Backward(g *tensor.Tensor) *tensor.Tensor {
	dx := g.Clone()
	dx.Shape = append([]int(nil), f.inShape...)
	return dx
}

// Params is empty: flattening learns nothing.
func (f *Flatten) Params() []Param { return nil }

var _ Layer = (*Flatten)(nil)

func (f *Flatten) replica() Layer { return new(Flatten) }
