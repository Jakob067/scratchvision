package motion

import (
	"fmt"
	"image"
)

// Config tunes the sensitivity of a Detector.
type Config struct {
	PixelThreshold int     // brightness change (0-255) that counts a pixel as changed
	ScoreThreshold float64 // fraction of changed pixels that counts as motion
	HoldFrames     int     // frames that motion stays reported after it stops
}

// DefaultConfig is a starting point for an indoor webcam.
func DefaultConfig() Config {
	return Config{PixelThreshold: 20, ScoreThreshold: 0.01, HoldFrames: 8}
}

func (c Config) validate() error {
	if c.PixelThreshold < 0 || c.PixelThreshold > 255 {
		return fmt.Errorf("motion: pixel threshold %d outside 0-255", c.PixelThreshold)
	}
	if !(c.ScoreThreshold >= 0 && c.ScoreThreshold <= 1) {
		return fmt.Errorf("motion: score threshold %v outside 0-1", c.ScoreThreshold)
	}
	if c.HoldFrames < 0 {
		return fmt.Errorf("motion: negative hold frames %d", c.HoldFrames)
	}
	return nil
}

// Result describes one frame compared with the one before it.
type Result struct {
	Score  float64 // fraction of changed pixels
	Moving bool
}

// Detector compares each frame with the previous one. It is not safe for
// concurrent use.
type Detector struct {
	cfg  Config
	prev *image.Gray
	hold int // frames left to keep reporting motion
}

// New returns a Detector with the given settings.
func New(cfg Config) (*Detector, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return &Detector{cfg: cfg}, nil
}

// Update processes the next frame. The first frame has nothing to be compared
// with and reports no motion.
func (d *Detector) Update(img *image.Gray) (Result, error) {
	if d.prev == nil {
		d.prev = clone(img)
		return Result{}, nil
	}
	delta, err := diff(d.prev, img)
	if err != nil {
		return Result{}, err
	}
	d.prev = clone(img)
	removeShift(delta)

	s := score(delta, d.cfg.PixelThreshold)
	// Real movement has brief pauses; holding the state avoids flicker.
	moving := s > d.cfg.ScoreThreshold
	if moving {
		d.hold = d.cfg.HoldFrames
	} else if d.hold > 0 {
		d.hold--
		moving = true
	}
	return Result{Score: s, Moving: moving}, nil
}

// clone copies a frame so the caller may reuse its buffer.
func clone(img *image.Gray) *image.Gray {
	size := img.Rect.Size()
	c := image.NewGray(image.Rect(0, 0, size.X, size.Y))
	for y := range size.Y {
		copy(c.Pix[y*c.Stride:][:size.X], img.Pix[y*img.Stride:][:size.X])
	}
	return c
}
