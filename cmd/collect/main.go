// Command collect records labelled webcam frames for training.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"time"

	"deskwatch/internal/dataset"
	"deskwatch/internal/frame/ffmpeg"
)

func main() {
	o := parseFlags()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := record(ctx, o); err != nil {
		fmt.Fprintln(os.Stderr, "collect:", err)
		os.Exit(1)
	}
}

func record(ctx context.Context, o options) error {
	if err := o.validate(); err != nil {
		return err
	}
	w, err := dataset.NewWriter(o.dir, o.label)
	if err != nil {
		return err
	}
	camera := ffmpeg.DefaultConfig()
	camera.Device = o.device
	src, err := ffmpeg.Open(ctx, camera)
	if err != nil {
		return err
	}
	defer src.Close()

	fmt.Printf("Recording %d frames for %s in ", o.n, o.label)
	if err := countdown(ctx, os.Stdout, 3, time.Second); err != nil {
		if ctx.Err() != nil {
			return nil // Ctrl+C before anything was recorded
		}
		return err
	}
	saved, err := collect(ctx, src, w, o.label, o.n, o.every, os.Stdout)
	if ctx.Err() != nil {
		// Ctrl+C is a normal way to stop; every saved frame is complete.
		fmt.Printf("Stopped after %d of %d frames; they are kept.\n", saved, o.n)
	} else if err != nil {
		return err
	}
	return summary(os.Stdout, o.dir)
}
