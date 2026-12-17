// Package ffmpeg reads webcam frames from an ffmpeg process. It is the macOS
// implementation of frame.Source.
package ffmpeg

import (
	"errors"
	"fmt"
)

// Config selects the camera and the shape of the frames.
type Config struct {
	Device string // avfoundation video device: index or name
	Width  int
	Height int
	FPS    int // frames per second delivered to the caller
}

// DefaultConfig is small enough to process quickly and large enough to see
// hand movements.
func DefaultConfig() Config {
	return Config{Device: "0", Width: 320, Height: 180, FPS: 15}
}

func (c Config) validate() error {
	if c.Device == "" {
		return errors.New("ffmpeg: empty device")
	}
	if c.Width <= 0 || c.Height <= 0 {
		return fmt.Errorf("ffmpeg: invalid size %dx%d", c.Width, c.Height)
	}
	if c.FPS <= 0 {
		return fmt.Errorf("ffmpeg: invalid fps %d", c.FPS)
	}
	return nil
}
