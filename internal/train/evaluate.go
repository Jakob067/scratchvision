package train

import (
	"deskwatch/internal/nn"
	"deskwatch/internal/tensor"
)

// Score sums up how a network does on a set of examples.
type Score struct {
	Loss     float64 // mean loss
	Accuracy float64 // fraction of right answers, 0 to 1
	N        int     // number of examples
}

// Predict returns the class with the highest score.
func Predict(logits *tensor.Tensor) int {
	best := 0
	for k, z := range logits.Data {
		if z > logits.Data[best] {
			best = k
		}
	}
	return best
}

// evaluate runs one example forward only and returns its loss and whether
// the prediction was right.
func evaluate(net *nn.Network, ex Example) (float64, bool, error) {
	out, err := net.Forward(ex.X)
	if err != nil {
		return 0, false, err
	}
	loss, _ := nn.SoftmaxCrossEntropy(out, ex.Class)
	return loss, Predict(out) == ex.Class, nil
}

// Evaluate measures the network on examples without changing it.
func (t *Trainer) Evaluate(examples []Example) (Score, error) {
	if len(examples) == 0 {
		return Score{}, nil
	}
	total, err := t.pool.run(examples, func(net *nn.Network, ex Example) (result, error) {
		loss, ok, err := evaluate(net, ex)
		r := result{loss: loss}
		if ok {
			r.right = 1
		}
		return r, err
	})
	if err != nil {
		return Score{}, err
	}
	n := len(examples)
	return Score{Loss: total.loss / float64(n), Accuracy: float64(total.right) / float64(n), N: n}, nil
}
