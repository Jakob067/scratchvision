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
