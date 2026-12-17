package train

import (
	"fmt"
	"math/rand/v2"

	"deskwatch/internal/nn"
)

// Config sets how a network is trained.
type Config struct {
	LearningRate float64
	BatchSize    int  // examples per weight update
	Flip         bool // mirror training examples at random
}

func (c Config) validate() error {
	if !(c.LearningRate > 0) {
		return fmt.Errorf("train: learning rate must be positive, got %v", c.LearningRate)
	}
	if c.BatchSize < 1 {
		return fmt.Errorf("train: batch size must be at least 1, got %d", c.BatchSize)
	}
	return nil
}

// Trainer trains one network.
type Trainer struct {
	net *nn.Network
	cfg Config
	rng *rand.Rand // shuffling and flipping; seeded, so runs repeat exactly
}

// New returns a trainer for net.
func New(net *nn.Network, cfg Config, seed uint64) (*Trainer, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &Trainer{net: net, cfg: cfg, rng: rand.New(rand.NewPCG(seed, seed+1))}, nil
}

// learn runs one example forward and backward, adding to the gradients of
// net, and returns its loss.
func learn(net *nn.Network, ex Example) (float64, error) {
	out, err := net.Forward(ex.X)
	if err != nil {
		return 0, err
	}
	loss, grad := nn.SoftmaxCrossEntropy(out, ex.Class)
	net.Backward(grad)
	return loss, nil
}

// batch trains on one mini-batch: it sums the gradients of all examples and
// then takes a single step. Averaging over a batch gives a steadier
// direction than one example, and is far cheaper than using all of them.
// It returns the mean loss.
func (t *Trainer) batch(batch []Example) (float64, error) {
	total := 0.0
	for _, ex := range batch {
		loss, err := learn(t.net, ex)
		if err != nil {
			return 0, err
		}
		total += loss
	}
	Step(t.net.Params(), t.cfg.LearningRate, len(batch))
	return total / float64(len(batch)), nil
}
