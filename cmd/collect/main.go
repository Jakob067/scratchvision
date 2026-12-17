// Command collect records labelled webcam frames for training.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"deskwatch/internal/dataset"
	"deskwatch/internal/frame/ffmpeg"
)

func main() {
	label := flag.String("label", "", "folder for the frames, e.g. person/yes (required)")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := record(ctx, *label); err != nil {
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

	n := 200
	fmt.Printf("Recording %d frames for %s in ", n, label)
	if err := countdown(ctx, os.Stdout, 3, time.Second); err != nil {
		if ctx.Err() != nil {
			return nil // Ctrl+C before anything was recorded
		}
		return err
	}
	saved, err := collect(ctx, src, w, label, n, 500*time.Millisecond, os.Stdout)
	if ctx.Err() != nil {
		// Ctrl+C is a normal way to stop; every saved frame is complete.
		fmt.Printf("Stopped after %d of %d frames; they are kept.\n", saved, n)
		return nil
	}
	return err
}
