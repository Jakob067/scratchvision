package nn

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"deskwatch/internal/tensor"
)

// smallNet builds conv → ReLU → pool → flatten → dense for a 1×size×size
// input, with denseIn inputs to the last layer.
func smallNet(t *testing.T, size, denseIn int) (*Network, error) {
	t.Helper()
	conv, err := NewConv2D(1, 2, 3, 1)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := NewMaxPool(2)
	if err != nil {
		t.Fatal(err)
	}
	dense, err := NewDense(denseIn, 2)
	if err != nil {
		t.Fatal(err)
	}
	return NewNetwork([]int{1, size, size}, conv, new(ReLU), pool, new(Flatten), dense)
}

func TestNetworkShapes(t *testing.T) {
	n, err := smallNet(t, 8, 2*4*4)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(n.OutShape(), []int{2}) {
		t.Errorf("output %v, want [2]", n.OutShape())
	}
	if len(n.Params()) != 4 {
		t.Errorf("%d params, want 4 (conv and dense weights and biases)", len(n.Params()))
	}
	if _, err := n.Forward(tensor.New(1, 8, 8)); err != nil {
		t.Error(err)
	}
	if _, err := n.Forward(tensor.New(1, 4, 4)); err == nil {
		t.Error("wrong input shape: want error")
	}
}

func TestNetworkRejectsMismatch(t *testing.T) {
	_, err := smallNet(t, 8, 16) // the dense layer would need 32 inputs
	if err == nil || !strings.Contains(err.Error(), "layer 4") {
		t.Errorf("got %v, want an error naming layer 4", err)
	}
}

func TestNetworkGradients(t *testing.T) {
	// Every layer passed its own check; this one checks that they also work
	// together, gradients flowing back through the whole chain.
	rng := rand.New(rand.NewPCG(7, 7))
	n, err := smallNet(t, 4, 2*2*2)
	if err != nil {
		t.Fatal(err)
	}
	randomize(rng, n.Params())
	if err := gradCheck(n.forward, n.Backward, n.Params(), randomTensor(rng, 1, 4, 4)); err != nil {
		t.Error(err)
	}
}

func TestNetworkLossGradient(t *testing.T) {
	// The same, ending in the real loss instead of the check's weighted sum.
	rng := rand.New(rand.NewPCG(8, 8))
	n, err := smallNet(t, 4, 2*2*2)
	if err != nil {
		t.Fatal(err)
	}
	randomize(rng, n.Params())
	x := randomTensor(rng, 1, 4, 4)
	loss := func() float64 { l, _ := SoftmaxCrossEntropy(n.forward(x), 1); return l }

	for _, p := range n.Params() {
		p.Grad.Zero()
	}
	_, g := SoftmaxCrossEntropy(n.forward(x), 1)
	dx := n.Backward(g)
	if err := compare("input", x, dx, loss); err != nil {
		t.Error(err)
	}
	for i, p := range n.Params() {
		if err := compare(fmt.Sprintf("param %d", i), p.Value, p.Grad, loss); err != nil {
			t.Error(err)
		}
	}
}

func TestReplica(t *testing.T) {
	rng := rand.New(rand.NewPCG(9, 9))
	n, err := smallNet(t, 4, 2*2*2)
	if err != nil {
		t.Fatal(err)
	}
	randomize(rng, n.Params())
	r := n.Replica()
	x := randomTensor(rng, 1, 4, 4)

	a, _ := n.Forward(x)
	b, _ := r.Forward(x)
	if !slices.Equal(a.Data, b.Data) {
		t.Fatal("replica computes something else")
	}

	r.Backward(b)
	for i, p := range n.Params() {
		if slices.ContainsFunc(p.Grad.Data, func(v float64) bool { return v != 0 }) {
			t.Errorf("param %d: replica's Backward changed the original's gradient", i)
		}
	}

	n.Params()[0].Value.Data[0] += 1 // the weights are shared
	if r.Params()[0].Value.Data[0] != n.Params()[0].Value.Data[0] {
		t.Error("replica does not share the weights")
	}
}
