package imgutil

import (
	"image"
	"testing"
)

func TestCenterCrop(t *testing.T) {
	tests := []struct{ in, want image.Rectangle }{
		{image.Rect(0, 0, 640, 480), image.Rect(0, 60, 640, 420)},    // landscape 4:3
		{image.Rect(0, 0, 480, 640), image.Rect(0, 185, 480, 455)},   // portrait
		{image.Rect(0, 0, 320, 180), image.Rect(0, 0, 320, 180)},     // already 16:9
		{image.Rect(0, 0, 400, 180), image.Rect(40, 0, 360, 180)},    // too wide
		{image.Rect(10, 10, 650, 490), image.Rect(10, 70, 650, 430)}, // offset origin
	}
	for _, tt := range tests {
		if got := CenterCrop(tt.in, 16, 9); got != tt.want {
			t.Errorf("%v: got %v, want %v", tt.in, got, tt.want)
		}
	}
}
