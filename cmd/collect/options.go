package main

import (
	"errors"
	"flag"
	"fmt"
	"time"

	"deskwatch/internal/frame/ffmpeg"
)

// options holds the command-line flags.
type options struct {
	label  string
	dir    string
	device string
	n      int
	every  time.Duration
}

func parseFlags() options {
	o := options{device: ffmpeg.DefaultConfig().Device}
	flag.StringVar(&o.label, "label", "", "folder for the frames, e.g. person/yes (required)")
	flag.StringVar(&o.dir, "dir", "data", "root folder of the dataset")
	flag.StringVar(&o.device, "device", o.device, "camera index or name")
	flag.IntVar(&o.n, "n", 200, "number of frames to record")
	flag.DurationVar(&o.every, "every", 500*time.Millisecond, "pause between frames")
	flag.Parse()
	return o
}

func (o options) validate() error {
	if o.label == "" {
		return errors.New("-label is required, e.g. -label person/yes")
	}
	if o.n <= 0 {
		return fmt.Errorf("-n must be positive, got %d", o.n)
	}
	if o.every < 0 {
		return fmt.Errorf("-every must not be negative, got %v", o.every)
	}
	return nil
}
