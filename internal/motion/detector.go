package motion

import (
	"fmt"
	"image"
)

// Config tunes the sensitivity of a Detector.
type Config struct {
	PixelThreshold int     // brightness change (0-255) that counts a pixel as changed
	ScoreThreshold float64 // fraction of changed pixels that counts as motion
}

// DefaultConfig is a starting point for an indoor webcam.
func DefaultConfig() Config {
	return Config{PixelThreshold: 20, ScoreThreshold: 0.01}
}

func (c Config) validate() error {
	if c.PixelThreshold < 0 || c.PixelThreshold > 255 {
		return fmt.Errorf("motion: pixel threshold %d outside 0-255", c.PixelThreshold)
	}
	if !(c.ScoreThreshold >= 0 && c.ScoreThreshold <= 1) {
		return fmt.Errorf("motion: score threshold %v outside 0-1", c.ScoreThreshold)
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
	return Result{Score: s, Moving: s > d.cfg.ScoreThreshold}, nil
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
