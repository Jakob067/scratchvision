package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"deskwatch/internal/frame"
	"deskwatch/internal/motion"
)

// run reports motion for every frame until the source ends. With inPlace set,
// each report overwrites the previous one, which suits a terminal; otherwise
// there is one line per frame, which suits pipes and files.
func run(ctx context.Context, src frame.Source, det *motion.Detector, w io.Writer, inPlace bool) error {
	format := "%s\n"
	if inPlace {
		format = "\r%s" // return to the start of the line
		defer fmt.Fprintln(w)
	}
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
		if _, err := fmt.Fprintf(w, format, status(res)); err != nil {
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
