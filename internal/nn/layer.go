// Package nn implements a small convolutional neural network: layers that
// compute their output forward and their gradients backward, and a loss.
package nn

import "deskwatch/internal/tensor"

// Param is a learnable tensor, such as the weights of a layer, together with
// the gradient of the loss with respect to it. Training moves Value a small
// step against Grad, which is the direction in which the loss falls.
type Param struct {
	Value *tensor.Tensor
	Grad  *tensor.Tensor
	// FanIn is how many inputs each output adds up through these weights;
	// it sets the scale of their random start values. It is 0 for biases,
	// which start at 0.
	FanIn int
}

func newParam(shape ...int) Param {
	return Param{Value: tensor.New(shape...), Grad: tensor.New(shape...)}
}

func newWeights(fanIn int, shape ...int) Param {
	p := newParam(shape...)
	p.FanIn = fanIn
	return p
}

// Layer is one step of a network.
//
// Forward and Backward trust that their input has a shape OutShape
// accepted: a network checks the shapes once when it is built, so a wrong
// shape here is a bug in the program and panics, like an index out of range.
// A layer remembers its last input, so it is not safe for concurrent use.
type Layer interface {
	// OutShape returns the output shape for an input shape, or an error if
	// the layer cannot take that input.
	OutShape(in []int) ([]int, error)
	// Forward computes the output and remembers what Backward needs.
	Forward(x *tensor.Tensor) *tensor.Tensor
	// Backward takes dLoss/dOutput for the last Forward call and returns
	// dLoss/dInput. It adds the gradients of the layer's own parameters to
	// their Grad, so that gradients of several examples can be summed.
	Backward(grad *tensor.Tensor) *tensor.Tensor
	// Params returns the learnable parameters, if any.
	Params() []Param
	// replica returns a copy that shares the weights but has its own
	// gradients and its own memory of the last input. Being unexported, it
	// limits Layer to the layers of this package.
	replica() Layer
}

// share returns a parameter with the same values and its own, zero gradient.
func (p Param) share() Param {
	return Param{Value: p.Value, Grad: tensor.New(p.Grad.Shape...), FanIn: p.FanIn}
}
