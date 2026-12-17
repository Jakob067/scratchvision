package main

import (
	"context"
	"fmt"
	"image"
	"io"
	"time"

	"deskwatch/internal/frame"
)

const cameraHint = "deskwatch: waiting for the camera, which can take a few seconds to start. " +
	"If nothing appears, check that your terminal app may use the camera " +
	"(System Settings > Privacy & Security > Camera)."

// hinted explains a silent camera. The camera can take several seconds to
// deliver its first frame, and without permission ffmpeg blocks without
// printing any error.
type hinted struct {
	frame.Source
	timer *time.Timer
}

func withHint(src frame.Source, w io.Writer, after time.Duration) *hinted {
	return &hinted{
		Source: src,
		timer:  time.AfterFunc(after, func() { fmt.Fprintln(w, cameraHint) }),
	}
}

// Next cancels the hint once a frame has arrived.
func (h *hinted) Next(ctx context.Context) (*image.Gray, error) {
	img, err := h.Source.Next(ctx)
	h.timer.Stop()
	return img, err
}
