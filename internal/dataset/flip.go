package dataset

import "deskwatch/internal/tensor"

// Flip mirrors an input of shape [C, H, W] left to right. A mirrored person
// is still a person, so flipping training frames at random gives the
// network more variety at no cost, which helps against memorising.
func Flip(t *tensor.Tensor) *tensor.Tensor {
	out := tensor.New(t.Shape...)
	w := t.Shape[2]
	for row := 0; row < len(t.Data); row += w {
		for x := range w {
			out.Data[row+x] = t.Data[row+w-1-x]
		}
	}
	return out
}
