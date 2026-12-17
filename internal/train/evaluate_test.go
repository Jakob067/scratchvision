package train

import (
	"testing"

	"deskwatch/internal/nn"
	"deskwatch/internal/tensor"
)

func TestEvaluate(t *testing.T) {
	// One input; output 1 rises with it, output 0 falls: positive inputs
	// are predicted as class 1.
	d, err := nn.NewDense(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	copy(d.W.Value.Data, []float64{-1, 1})
	net, err := nn.NewNetwork([]int{1}, d)
	if err != nil {
		t.Fatal(err)
	}
	ex := func(v float64, class int) Example {
		x := tensor.New(1)
		x.Data[0] = v
		return Example{X: x, Class: class}
	}
	tr := newTrainer(t, net, Config{LearningRate: 0.1, BatchSize: 1, Workers: 2})
	score, err := tr.Evaluate([]Example{ex(1, 1), ex(-1, 0), ex(1, 0)})
	if err != nil {
		t.Fatal(err)
	}
	if score.N != 3 || score.Accuracy != 2.0/3 {
		t.Errorf("got %+v, want 3 examples, 2/3 right", score)
	}
	if empty, err := tr.Evaluate(nil); err != nil || empty.N != 0 {
		t.Errorf("no examples: got %+v, %v", empty, err)
	}
}

func TestPredict(t *testing.T) {
	z := tensor.New(3)
	copy(z.Data, []float64{0.1, 2, -1})
	if got := Predict(z); got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}
