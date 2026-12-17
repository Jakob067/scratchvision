package model

import (
	"slices"
	"testing"
)

func TestBuild(t *testing.T) {
	net, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(net.OutShape(), []int{2}) {
		t.Errorf("output %v, want [2]", net.OutShape())
	}
	n := 0
	for _, p := range net.Params() {
		n += len(p.Value.Data)
	}
	// conv 8·1·9+8, conv 16·8·9+16, conv 32·16·9+32, dense 1440·2+2
	if want := 80 + 1168 + 4640 + 2882; n != want {
		t.Errorf("%d weights, want %d", n, want)
	}
}
