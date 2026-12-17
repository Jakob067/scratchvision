package motion

import (
	"image"
	"testing"
)

// scene is a flat 20x20 background with a bright 5x5 square at (x, y).
func scene(x, y int) *image.Gray {
	img := image.NewGray(image.Rect(0, 0, 20, 20))
	for i := range img.Pix {
		img.Pix[i] = 100
	}
	for dy := range 5 {
		for dx := range 5 {
			img.Pix[(y+dy)*img.Stride+x+dx] = 220
		}
	}
	return img
}

func newDetector(t *testing.T) *Detector {
	t.Helper()
	d, err := New(DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func update(t *testing.T, d *Detector, img *image.Gray) Result {
	t.Helper()
	r, err := d.Update(img)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestDetector(t *testing.T) {
	d := newDetector(t)
	if r := update(t, d, scene(0, 0)); r.Moving {
		t.Error("first frame reported motion")
	}
	if r := update(t, d, scene(0, 0)); r.Moving || r.Score != 0 {
		t.Errorf("still scene: %+v", r)
	}
	// The square jumps: 25 pixels vanish and 25 appear, out of 400.
	if r := update(t, d, scene(10, 10)); !r.Moving || r.Score != 0.125 {
		t.Errorf("moved square: %+v", r)
	}
}

func TestDetectorCopiesFrames(t *testing.T) {
	d := newDetector(t)
	img := scene(0, 0)
	update(t, d, img)
	copy(img.Pix, scene(10, 10).Pix) // the caller reuses its buffer
	if r := update(t, d, img); !r.Moving {
		t.Errorf("reused buffer hid the motion: %+v", r)
	}
}

func TestNewRejectsBadConfig(t *testing.T) {
	for _, c := range []Config{{PixelThreshold: -1}, {PixelThreshold: 256}, {ScoreThreshold: 2}} {
		if _, err := New(c); err == nil {
			t.Errorf("%+v: want error", c)
		}
	}
}

func TestDetectorHold(t *testing.T) {
	d, err := New(Config{PixelThreshold: 20, ScoreThreshold: 0.01, HoldFrames: 2})
	if err != nil {
		t.Fatal(err)
	}
	update(t, d, scene(0, 0))
	update(t, d, scene(10, 10))
	for i, want := range []bool{true, true, false} {
		if r := update(t, d, scene(10, 10)); r.Moving != want {
			t.Errorf("still frame %d: moving = %v, want %v", i+1, r.Moving, want)
		}
	}
}
