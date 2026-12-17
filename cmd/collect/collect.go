package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"deskwatch/internal/dataset"
	"deskwatch/internal/frame"
)

// collect saves n frames from src, waiting every between them. The pause gives
// you time to move, so the frames differ: a hundred near-identical frames teach
// the network little more than one. It returns how many frames were saved.
func collect(ctx context.Context, src frame.Source, w *dataset.Writer, label string, n int, every time.Duration, out io.Writer) (int, error) {
	defer fmt.Fprintln(out)
	for saved := 0; saved < n; saved++ {
		if saved > 0 {
			if err := sleep(ctx, every); err != nil {
				return saved, err
			}
		}
		img, err := src.Next(ctx)
		if err != nil {
			return saved, err
		}
		if _, err := w.Save(img); err != nil {
			return saved, err
		}
		fmt.Fprintf(out, "\r%s: %d/%d", label, saved+1, n)
	}
	return n, nil
}

// sleep waits for d, or less if ctx is done first.
func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
