package nn

import (
	"math"
	"math/rand/v2"
	"testing"

	"deskwatch/internal/tensor"
)

func logits(z ...float64) *tensor.Tensor {
	t := tensor.New(len(z))
	copy(t.Data, z)
	return t
}

func TestSoftmaxCrossEntropy(t *testing.T) {
	// Two equal scores: 50/50, loss ln 2.
	loss, grad := SoftmaxCrossEntropy(logits(0, 0), 0)
	if math.Abs(loss-math.Ln2) > 1e-12 {
		t.Errorf("loss %v, want ln 2", loss)
	}
	if grad.Data[0] != -0.5 || grad.Data[1] != 0.5 {
		t.Errorf("grad %v, want [-0.5 0.5]", grad.Data)
	}
}

func TestSoftmaxLargeScores(t *testing.T) {
	loss, _ := SoftmaxCrossEntropy(logits(1000, 0), 0)
	if math.IsNaN(loss) || loss > 1e-12 {
		t.Errorf("confident right answer: loss %v, want about 0", loss)
	}
	p := Softmax(logits(1000, 999))
	if math.Abs(p[0]+p[1]-1) > 1e-12 {
		t.Errorf("probabilities %v do not add up to 1", p)
	}
}

func TestSoftmaxCrossEntropyGradients(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 3))
	z := randomTensor(rng, 3)
	_, grad := SoftmaxCrossEntropy(z, 2)
	loss := func() float64 { l, _ := SoftmaxCrossEntropy(z, 2); return l }
	if err := compare("logits", z, grad, loss); err != nil {
		t.Error(err)
	}
}
