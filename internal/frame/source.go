// Package frame defines where video frames come from.
package frame

import (
	"context"
	"image"
)

// Source delivers grayscale video frames. Detectors depend only on this
// interface, so a camera backend can be swapped without touching them.
type Source interface {
	// Next blocks until a frame is available or ctx is done. It returns
	// io.EOF when the source has no more frames.
	Next(ctx context.Context) (*image.Gray, error)
	// Close releases the camera or process behind the source.
	Close() error
}
