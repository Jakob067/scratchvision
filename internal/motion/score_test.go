package motion

import "testing"

func TestCountChanged(t *testing.T) {
	if got := countChanged([]int{0, 10, -10, 11, -11}, 10); got != 2 {
		t.Errorf("got %d, want 2", got)
	}
}
