package main

import (
	"context"
	"image"
	"testing"
	"time"
)

type chanWriter chan string

func (c chanWriter) Write(p []byte) (int, error) {
	c <- string(p)
	return len(p), nil
}

func TestHint(t *testing.T) {
	silent := make(chanWriter, 1)
	withHint(&fakeSource{}, silent, time.Millisecond)
	select {
	case <-silent:
	case <-time.After(time.Second):
		t.Error("no hint although no frame arrived")
	}

	quiet := make(chanWriter, 1)
	h := withHint(&fakeSource{image.NewGray(image.Rect(0, 0, 1, 1))}, quiet, 50*time.Millisecond)
	h.Next(context.Background())
	select {
	case <-quiet:
		t.Error("hint although a frame arrived")
	case <-time.After(150 * time.Millisecond):
	}
}
