package nn

import (
	"math"
	"math/rand/v2"
)

// HeInit gives every weight a random start value with standard deviation
// sqrt(2 / FanIn) and leaves the biases at 0.
//
// The values must be random: filters that start out equal would receive
// equal gradients and stay equal forever. Their scale matters too. Each
// output adds up FanIn products, and ReLU zeroes about half of them; this
// scale keeps the size of the values roughly constant from layer to layer.
// Larger weights would let the values explode through the layers, smaller
// ones would let them fade away, and in both cases learning stalls.
//
// Passing a random source with a fixed seed makes training reproducible.
func HeInit(params []Param, rng *rand.Rand) {
	for _, p := range params {
		if p.FanIn == 0 {
			continue
		}
		std := math.Sqrt(2 / float64(p.FanIn))
		for i := range p.Value.Data {
			p.Value.Data[i] = rng.NormFloat64() * std
		}
	}
}
