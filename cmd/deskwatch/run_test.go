package main

import (
	"context"
	"image"
	"io"
	"strings"
	"testing"

	"deskwatch/internal/motion"
)

// fakeSource replays a fixed list of frames.
type fakeSource []*image.Gray

func (f *fakeSource) Next(context.Context) (*image.Gray, error) {
	if len(*f) == 0 {
		return nil, io.EOF
	}
	img := (*f)[0]
	*f = (*f)[1:]
	return img, nil
}

func (f *fakeSource) Close() error { return nil }

func TestRun(t *testing.T) {
	dark := image.NewGray(image.Rect(0, 0, 4, 4))
	spot := image.NewGray(image.Rect(0, 0, 4, 4))
	spot.Pix[0] = 255

	det, err := motion.New(motion.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := run(context.Background(), &fakeSource{dark, spot}, det, &out, false); err != nil {
		t.Fatal(err)
	}
	want := "motion: no   score: 0.000\nmotion: yes  score: 0.062\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestRunInPlace(t *testing.T) {
	dark := image.NewGray(image.Rect(0, 0, 4, 4))
	det, err := motion.New(motion.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := run(context.Background(), &fakeSource{dark, dark}, det, &out, true); err != nil {
		t.Fatal(err)
	}
	want := "\rmotion: no   score: 0.000\rmotion: no   score: 0.000\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
