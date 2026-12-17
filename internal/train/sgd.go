// Package train teaches a network from labelled examples with stochastic
// gradient descent (SGD).
package train

import (
	"deskwatch/internal/nn"
	"deskwatch/internal/tensor"
)

// Example is one network input with its correct class.
type Example struct {
	X     *tensor.Tensor
	Class int
}

// Step moves every parameter a small step against its gradient, the
// direction in which the loss falls:
//
//	v ← v − lr · g / n
//
// The gradients were summed over n examples, so dividing by n uses their
// average. The learning rate lr sets the step size: too large and training
// overshoots and the loss jumps around or explodes, too small and it crawls.
// Afterwards the gradients are zeroed for the next batch.
func Step(params []nn.Param, lr float64, n int) {
	scale := lr / float64(n)
	for _, p := range params {
		for i, g := range p.Grad.Data {
			p.Value.Data[i] -= scale * g
		}
		p.Grad.Zero()
	}
}
