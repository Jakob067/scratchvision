// Command collect records labelled webcam frames for training.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"deskwatch/internal/dataset"
	"deskwatch/internal/frame/ffmpeg"
)

func main() {
	label := flag.String("label", "", "folder for the frames, e.g. person/yes (required)")
	flag.Parse()
	if err := record(context.Background(), *label); err != nil {
		fmt.Fprintln(os.Stderr, "collect:", err)
		os.Exit(1)
	}
}

func record(ctx context.Context, label string) error {
	if label == "" {
		return errors.New("-label is required, e.g. -label person/yes")
	}
	w, err := dataset.NewWriter("data", label)
	if err != nil {
		return err
	}
	src, err := ffmpeg.Open(ctx, ffmpeg.DefaultConfig())
	if err != nil {
		return err
	}
	defer src.Close()
	_, err = collect(ctx, src, w, label, 200, 500*time.Millisecond, os.Stdout)
	return err
}
