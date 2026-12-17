package train

import (
	"math/rand/v2"
	"testing"

	"deskwatch/internal/nn"
	"deskwatch/internal/tensor"
)

// tinyNet is conv → ReLU → pool → flatten → dense for 1×8×8 inputs.
func tinyNet(t *testing.T) *nn.Network {
	t.Helper()
	conv, err := nn.NewConv2D(1, 4, 3, 1)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := nn.NewMaxPool(2)
	if err != nil {
		t.Fatal(err)
	}
	dense, err := nn.NewDense(4*4*4, 2)
	if err != nil {
		t.Fatal(err)
	}
	net, err := nn.NewNetwork([]int{1, 8, 8}, conv, new(nn.ReLU), pool, new(nn.Flatten), dense)
	if err != nil {
		t.Fatal(err)
	}
	nn.HeInit(net.Params(), rand.New(rand.NewPCG(1, 1)))
	return net
}

// brightDark returns 1×8×8 images: bright ones are class 1, dark ones
// class 0, each pixel with noise. A task simple enough that any working
// training loop must learn it.
func brightDark(rng *rand.Rand, n int) []Example {
	exs := make([]Example, n)
	for i := range exs {
		class := rng.IntN(2)
		x := tensor.New(1, 8, 8)
		for j := range x.Data {
			x.Data[j] = 0.5*float64(class) - 0.25 + 0.5*(rng.Float64()-0.5)
		}
		exs[i] = Example{X: x, Class: class}
	}
	return exs
}

func newTrainer(t *testing.T, net *nn.Network, cfg Config) *Trainer {
	t.Helper()
	tr, err := New(net, cfg, 1)
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

func TestBatchLowersLoss(t *testing.T) {
	batch := brightDark(rand.New(rand.NewPCG(2, 2)), 16)
	tr := newTrainer(t, tinyNet(t), Config{LearningRate: 0.1, BatchSize: 16, Workers: 2})
	first, err := tr.batch(batch)
	if err != nil {
		t.Fatal(err)
	}
	var last float64
	for range 20 {
		if last, err = tr.batch(batch); err != nil {
			t.Fatal(err)
		}
	}
	if last >= first {
		t.Errorf("loss went from %.3f to %.3f, want lower", first, last)
	}
}

func TestNewRejectsBadConfig(t *testing.T) {
	for _, cfg := range []Config{
		{LearningRate: 0, BatchSize: 1, Workers: 1},
		{LearningRate: 0.1, BatchSize: 0, Workers: 1},
		{LearningRate: 0.1, BatchSize: 1, Workers: 0},
	} {
		if _, err := New(tinyNet(t), cfg, 1); err == nil {
			t.Errorf("%+v: want error", cfg)
		}
	}
}
