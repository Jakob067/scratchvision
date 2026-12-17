package nn

import (
	"fmt"
	"slices"

	"deskwatch/internal/tensor"
)

// Network runs layers one after another. It checks when it is built that
// every layer can take what the one before produces, so a mismatch shows up
// as an error at the start instead of a panic in the middle of training.
type Network struct {
	layers []Layer
	in     []int
	out    []int
}

// NewNetwork builds a network for inputs of shape in.
func NewNetwork(in []int, layers ...Layer) (*Network, error) {
	if len(in) == 0 || slices.ContainsFunc(in, func(d int) bool { return d <= 0 }) {
		return nil, fmt.Errorf("nn: invalid input shape %v", in)
	}
	shape := slices.Clone(in)
	for i, l := range layers {
		next, err := l.OutShape(shape)
		if err != nil {
			return nil, fmt.Errorf("nn: layer %d (%T): %w", i, l, err)
		}
		shape = next
	}
	return &Network{layers: layers, in: slices.Clone(in), out: shape}, nil
}

// OutShape is the shape of the network's output.
func (n *Network) OutShape() []int { return slices.Clone(n.out) }

// Forward runs every layer. The input comes from outside the program, so its
// shape is checked here; the layers then trust it.
func (n *Network) Forward(x *tensor.Tensor) (*tensor.Tensor, error) {
	if !slices.Equal(x.Shape, n.in) {
		return nil, fmt.Errorf("nn: network wants input %v, got %v", n.in, x.Shape)
	}
	return n.forward(x), nil
}

func (n *Network) forward(x *tensor.Tensor) *tensor.Tensor {
	for _, l := range n.layers {
		x = l.Forward(x)
	}
	return x
}

// Backward runs the layers in reverse order: each one turns the gradient of
// its output into the gradient of its input, which is the output gradient
// of the layer before. It returns the gradient of the network's input.
func (n *Network) Backward(g *tensor.Tensor) *tensor.Tensor {
	for _, l := range slices.Backward(n.layers) {
		g = l.Backward(g)
	}
	return g
}

// Params returns the learnable parameters of all layers.
func (n *Network) Params() []Param {
	var ps []Param
	for _, l := range n.layers {
		ps = append(ps, l.Params()...)
	}
	return ps
}

// Replica returns a copy of the network that shares the weights but has its
// own gradients and its own memory of the last input. Copies can run
// Forward and Backward at the same time, on different goroutines, as long as
// nobody changes the weights meanwhile.
func (n *Network) Replica() *Network {
	layers := make([]Layer, len(n.layers))
	for i, l := range n.layers {
		layers[i] = l.replica()
	}
	return &Network{layers: layers, in: n.in, out: n.out}
}
