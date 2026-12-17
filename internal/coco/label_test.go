package coco

import (
	"strings"
	"testing"
)

func TestBoxesByImage(t *testing.T) {
	d, err := Decode(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	got := d.BoxesByImage(1)
	if len(got) != 1 || len(got[1]) != 1 {
		t.Fatalf("got %v, want one box for image 1", got)
	}
	if want := (Box{10, 20, 110, 220}); got[1][0] != want {
		t.Errorf("got %v, want %v", got[1][0], want)
	}
}

func TestClassify(t *testing.T) {
	const area, min = 10000, 0.005 // a person needs at least 50 px²
	big := Box{0, 0, 10, 10}       // 100 px²
	tiny := Box{0, 0, 5, 5}        // 25 px²
	tests := []struct {
		people []Box
		want   Label
	}{
		{nil, NoPerson},
		{[]Box{big}, Person},
		{[]Box{tiny}, Unclear},
		{[]Box{tiny, big}, Person},
	}
	for _, tt := range tests {
		if got := Classify(tt.people, area, min); got != tt.want {
			t.Errorf("%v: got %v, want %v", tt.people, got, tt.want)
		}
	}
}
