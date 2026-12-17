// Command deskwatch watches the webcam and reports motion.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	"deskwatch/internal/frame/ffmpeg"
	"deskwatch/internal/motion"
)

func main() {
	camera := ffmpeg.DefaultConfig()
	flag.StringVar(&camera.Device, "device", camera.Device, "camera index or name")
	cfg := motion.DefaultConfig()
	flag.IntVar(&cfg.PixelThreshold, "pixel-threshold", cfg.PixelThreshold,
		"brightness change (0-255) that counts a pixel as changed")
	flag.Float64Var(&cfg.ScoreThreshold, "score-threshold", cfg.ScoreThreshold,
		"fraction of changed pixels (0-1) that counts as motion")
	flag.IntVar(&cfg.HoldFrames, "hold", cfg.HoldFrames,
		"frames that motion stays reported after it stops")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := watch(ctx, camera, cfg); err != nil {
		fmt.Fprintln(os.Stderr, "deskwatch:", err)
		os.Exit(1)
	}
}

// watch wires the camera to the detector. It is separate from main so that
// deferred calls run before the process exits.
func watch(ctx context.Context, camera ffmpeg.Config, cfg motion.Config) error {
	det, err := motion.New(cfg)
	if err != nil {
		return err
	}
	src, err := ffmpeg.Open(ctx, camera)
	if err != nil {
		return err
	}
	defer src.Close()
	err = run(ctx, withHint(src, os.Stderr, 10*time.Second), det, os.Stdout, isTerminal(os.Stdout))
	if ctx.Err() != nil {
		return nil // Ctrl+C is the normal way to stop
	}
	return err
}

// isTerminal reports whether f is a character device such as a terminal.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
