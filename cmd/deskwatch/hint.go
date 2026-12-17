package main

import (
	"context"
	"fmt"
	"image"
	"io"
	"time"

	"deskwatch/internal/frame"
)

const cameraHint = "deskwatch: still waiting for the first frame. Check that your terminal app " +
	"may use the camera (System Settings > Privacy & Security > Camera)."

// hinted explains a silent camera: without permission ffmpeg can block without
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
