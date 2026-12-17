// Command deskwatch watches the webcam and reports motion.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"deskwatch/internal/frame/ffmpeg"
	"deskwatch/internal/motion"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := watch(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "deskwatch:", err)
		os.Exit(1)
	}
}

// watch wires the camera to the detector. It is separate from main so that
// deferred calls run before the process exits.
func watch(ctx context.Context) error {
	det, err := motion.New(motion.DefaultConfig())
	if err != nil {
		return err
	}
	src, err := ffmpeg.Open(ctx, ffmpeg.DefaultConfig())
	if err != nil {
		return err
	}
	defer src.Close()
	err = run(ctx, src, det, os.Stdout)
	if ctx.Err() != nil {
		return nil // Ctrl+C is the normal way to stop
	}
	return err
}
