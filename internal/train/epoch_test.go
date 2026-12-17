package train

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestTrainingLearns(t *testing.T) {
	// The whole loop on a task any working training must learn.
	rng := rand.New(rand.NewPCG(3, 3))
	train, val := brightDark(rng, 200), brightDark(rng, 100)
	tr := newTrainer(t, tinyNet(t), Config{LearningRate: 0.1, BatchSize: 8, Flip: true, Workers: 2})
	for range 10 {
		if _, err := tr.Epoch(train); err != nil {
			t.Fatal(err)
		}
	}
	score, err := tr.Evaluate(val)
	if err != nil {
		t.Fatal(err)
	}
	if score.Accuracy < 0.95 {
		t.Errorf("validation accuracy %.2f, want at least 0.95", score.Accuracy)
	}
}

func TestEpochReproducible(t *testing.T) {
	train := brightDark(rand.New(rand.NewPCG(4, 4)), 50)
	loss := func() float64 {
		tr := newTrainer(t, tinyNet(t), Config{LearningRate: 0.1, BatchSize: 8, Flip: true, Workers: 2})
		l, err := tr.Epoch(train)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	if a, b := loss(), loss(); a != b {
		t.Errorf("same seed, losses %v and %v", a, b)
	}
}

func TestWorkersAgree(t *testing.T) {
	// Splitting a batch over workers changes only the order in which
	// gradients are added, so the results agree up to rounding.
	train := brightDark(rand.New(rand.NewPCG(5, 5)), 64)
	loss := func(workers int) float64 {
		tr := newTrainer(t, tinyNet(t), Config{LearningRate: 0.1, BatchSize: 16, Workers: workers})
		l, err := tr.Epoch(train)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	one, four := loss(1), loss(4)
	if math.Abs(one-four) > 1e-9 {
		t.Errorf("1 worker: loss %v, 4 workers: %v", one, four)
	}
}
