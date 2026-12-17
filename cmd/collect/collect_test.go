package main

import (
	"context"
	"errors"
	"image"
	"io"
	"strings"
	"testing"
	"time"

	"deskwatch/internal/dataset"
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

func frames(n int) *fakeSource {
	var f fakeSource
	for range n {
		f = append(f, image.NewGray(image.Rect(0, 0, 2, 2)))
	}
	return &f
}

func newWriter(t *testing.T) (*dataset.Writer, string) {
	t.Helper()
	root := t.TempDir()
	w, err := dataset.NewWriter(root, "person/yes")
	if err != nil {
		t.Fatal(err)
	}
	return w, root
}

func TestCollect(t *testing.T) {
	w, root := newWriter(t)
	var out strings.Builder
	saved, err := collect(context.Background(), frames(3), w, "person/yes", 2, 0, &out)
	if err != nil || saved != 2 {
		t.Fatalf("saved %d, err %v; want 2, nil", saved, err)
	}
	counts, err := dataset.Count(root)
	if err != nil {
		t.Fatal(err)
	}
	if counts["person/yes"] != 2 {
		t.Errorf("%d files on disk, want 2", counts["person/yes"])
	}
	if want := "\rperson/yes: 1/2\rperson/yes: 2/2\n"; out.String() != want {
		t.Errorf("output %q, want %q", out.String(), want)
	}
}

func TestCollectSourceEnds(t *testing.T) {
	w, _ := newWriter(t)
	saved, err := collect(context.Background(), frames(1), w, "x", 5, 0, io.Discard)
	if saved != 1 || !errors.Is(err, io.EOF) {
		t.Errorf("saved %d, err %v; want 1, io.EOF", saved, err)
	}
}

func TestCollectCancelled(t *testing.T) {
	w, _ := newWriter(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// The first frame is saved, then the pause notices the cancellation.
	saved, err := collect(ctx, frames(2), w, "x", 2, time.Hour, io.Discard)
	if saved != 1 || !errors.Is(err, context.Canceled) {
		t.Errorf("saved %d, err %v; want 1, context.Canceled", saved, err)
	}
}
