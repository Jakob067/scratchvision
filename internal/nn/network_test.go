package nn

import (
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
