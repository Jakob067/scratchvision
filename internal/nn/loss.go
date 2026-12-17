package nn

import (
	"fmt"
	"math"

	"deskwatch/internal/tensor"
)

// Softmax turns raw scores ("logits") into probabilities that are positive
// and add up to 1:
//
//	p[k] = exp(z[k]) / Σ_j exp(z[j])
//
// Subtracting the largest score first does not change the result but keeps
// exp from overflowing for large scores.
func Softmax(logits *tensor.Tensor) []float64 {
	top := math.Inf(-1)
	for _, z := range logits.Data {
		top = max(top, z)
	}
	p := make([]float64, len(logits.Data))
	sum := 0.0
	for k, z := range logits.Data {
		p[k] = math.Exp(z - top)
		sum += p[k]
	}
	for k := range p {
		p[k] /= sum
	}
	return p
}

// SoftmaxCrossEntropy measures how wrong the network is when target is the
// index of the right class. The loss is -log p[target]: 0 for a confident
// right answer, large for a confident wrong one.
//
// Computing softmax and loss together gives a remarkably simple gradient,
//
//	dL/dz[k] = p[k] - (1 if k == target else 0)
//
// so each score is pushed down by its probability and the right one up by 1.
// It panics if target is not a valid class index.
func SoftmaxCrossEntropy(logits *tensor.Tensor, target int) (float64, *tensor.Tensor) {
	if target < 0 || target >= len(logits.Data) {
		panic(fmt.Sprintf("nn: target %d out of range for %d classes", target, len(logits.Data)))
	}
	p := Softmax(logits)
	grad := tensor.New(logits.Shape...)
	copy(grad.Data, p)
	grad.Data[target]--
	return -math.Log(p[target]), grad
}
