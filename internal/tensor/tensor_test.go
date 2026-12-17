package tensor

import "testing"

func TestNew(t *testing.T) {
	x := New(2, 3)
	if len(x.Data) != 6 {
		t.Errorf("%d elements, want 6", len(x.Data))
	}
	for _, v := range x.Data {
		if v != 0 {
			t.Fatal("new tensor is not zero")
		}
	}
}

func TestNewPanicsOnBadShape(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("want panic")
		}
	}()
	New(2, 0)
}

func TestCloneIsIndependent(t *testing.T) {
	a := New(2)
	b := a.Clone()
	b.Data[0] = 1
	b.Shape[0] = 9
	if a.Data[0] != 0 || a.Shape[0] != 2 {
		t.Error("changing the clone changed the original")
	}
}

func TestZero(t *testing.T) {
	x := New(3)
	x.Data[1] = 5
	x.Zero()
	if x.Data[1] != 0 {
		t.Error("not zeroed")
	}
}

func TestIndex(t *testing.T) {
	x := New(2, 3, 4)
	if got := x.Index(1, 2, 3); got != 23 { // (1*3 + 2)*4 + 3
		t.Errorf("got %d, want 23", got)
	}
	x.Set(7, 0, 1, 2)
	if x.Data[6] != 7 || x.At(0, 1, 2) != 7 {
		t.Error("Set/At disagree with the flat layout")
	}
}

func TestIndexPanics(t *testing.T) {
	x := New(2, 3)
	for _, idx := range [][]int{{2, 0}, {0, -1}, {1}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%v: want panic", idx)
				}
			}()
			x.Index(idx...)
		}()
	}
}
