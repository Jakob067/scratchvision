package train

import (
	"slices"
	"testing"

	"deskwatch/internal/nn"
)

func TestStep(t *testing.T) {
	d, err := nn.NewDense(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	copy(d.W.Value.Data, []float64{1, 1})
	copy(d.W.Grad.Data, []float64{4, -2}) // summed over 2 examples
	Step(d.Params(), 0.5, 2)
	if want := []float64{0, 1.5}; !slices.Equal(d.W.Value.Data, want) {
		t.Errorf("weights %v, want %v", d.W.Value.Data, want)
	}
	if !slices.Equal(d.W.Grad.Data, []float64{0, 0}) {
		t.Error("gradients not zeroed")
	}
}
