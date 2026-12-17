package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"deskwatch/internal/frame"
	"deskwatch/internal/motion"
)

// run reports motion for every frame until the source ends.
func run(ctx context.Context, src frame.Source, det *motion.Detector, w io.Writer) error {
	for {
		img, err := src.Next(ctx)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		res, err := det.Update(img)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(w, status(res)); err != nil {
			return err
		}
	}
}

func status(r motion.Result) string {
	answer := "no"
	if r.Moving {
		answer = "yes"
	}
	return fmt.Sprintf("motion: %-3s  score: %.3f", answer, r.Score)
}
