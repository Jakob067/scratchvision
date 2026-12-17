// Package model defines the network of the person detector and stores its
// weights in a file.
package model

import (
	"deskwatch/internal/dataset"
	"deskwatch/internal/nn"
)

// Build returns the network with all weights 0; nn.HeInit or Read gives
// them values.
//
//	72×40 grey
//	→ conv 8  → ReLU → pool   36×20×8
//	→ conv 16 → ReLU → pool   18×10×16
//	→ conv 32 → ReLU → pool    9×5×32
//	→ flatten → dense 1440 → 2 (no person, person)
//
// Each stage finds patterns in the patterns of the one before: edges, then
// shapes made of edges, then parts made of shapes. Pooling halves the size
// in between, so the number of filters can grow without the work growing.
func Build() (*nn.Network, error) {
	var layers []nn.Layer
	in := 1
	for _, out := range []int{8, 16, 32} {
		conv, err := nn.NewConv2D(in, out, 3, 1)
		if err != nil {
			return nil, err
		}
		pool, err := nn.NewMaxPool(2)
		if err != nil {
			return nil, err
		}
		layers = append(layers, conv, new(nn.ReLU), pool)
		in = out
	}
	dense, err := nn.NewDense(in*(dataset.InputHeight/8)*(dataset.InputWidth/8), 2)
	if err != nil {
		return nil, err
	}
	layers = append(layers, new(nn.Flatten), dense)
	return nn.NewNetwork([]int{1, dataset.InputHeight, dataset.InputWidth}, layers...)
}
