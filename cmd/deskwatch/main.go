// Command deskwatch watches the webcam and reports motion.
package main

import (
	"context"
	"fmt"
	"os"

	"deskwatch/internal/frame/ffmpeg"
	"deskwatch/internal/motion"
)

func main() {
	if err := watch(context.Background()); err != nil {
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
	return run(ctx, src, det, os.Stdout)
}
