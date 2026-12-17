package ffmpeg

import (
	"errors"
	"fmt"
	"image"
	"io"
)

// readFrame reads one raw grayscale frame. A pipe may return a frame in many
// small chunks, so io.ReadFull loops until the buffer is full.
//
// It returns io.EOF if the stream ends between frames, and a different error if
// it ends inside one.
func readFrame(r io.Reader, width, height int) (*image.Gray, error) {
	img := image.NewGray(image.Rect(0, 0, width, height))
	n, err := io.ReadFull(r, img.Pix)
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, fmt.Errorf("ffmpeg: truncated frame, got %d of %d bytes: %w", n, len(img.Pix), err)
	}
	if err != nil {
		return nil, err
	}
	return img, nil
}
