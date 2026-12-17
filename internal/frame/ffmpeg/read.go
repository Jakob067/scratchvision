package ffmpeg

import (
	"image"
	"io"
)

// readFrame reads one raw grayscale frame. A pipe may return a frame in many
// small chunks, so io.ReadFull loops until the buffer is full.
func readFrame(r io.Reader, width, height int) (*image.Gray, error) {
	img := image.NewGray(image.Rect(0, 0, width, height))
	if _, err := io.ReadFull(r, img.Pix); err != nil {
		return nil, err
	}
	return img, nil
}
