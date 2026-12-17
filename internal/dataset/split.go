package dataset

import (
	"math"
	"math/rand/v2"
	"slices"
)

// Split sets aside a fraction of the samples for validation. Training never
// sees them, so they show how well the network does on frames it has not
// memorised. The samples are shuffled with a fixed seed first: the split is
// random, but the same in every run.
func Split(samples []Sample, valFraction float64, seed uint64) (train, val []Sample) {
	s := slices.Clone(samples)
	rng := rand.New(rand.NewPCG(seed, seed))
	rng.Shuffle(len(s), func(i, j int) { s[i], s[j] = s[j], s[i] })
	n := int(math.Round(float64(len(s)) * valFraction))
	return s[n:], s[:n]
}
