package main

import (
	"flag"
	"fmt"
	"runtime"
)

// options holds the command-line flags.
type options struct {
	annotations string
	images      string
	out         string
	minArea     float64
	limit       int
	workers     int
}

func parseFlags() options {
	var o options
	flag.StringVar(&o.annotations, "annotations", "data/raw/coco/annotations/instances_val2017.json", "COCO annotation file")
	flag.StringVar(&o.images, "images", "data/raw/coco/val2017", "folder of the COCO photos")
	flag.StringVar(&o.out, "out", "data/coco", "root folder for the frames")
	flag.Float64Var(&o.minArea, "min-area", 0.005, "fraction of the picture (0-1) a person must cover to count")
	flag.IntVar(&o.limit, "limit", 0, "convert at most this many photos (0: all)")
	flag.IntVar(&o.workers, "workers", runtime.NumCPU(), "photos converted at the same time")
	flag.Parse()
	return o
}

func (o options) validate() error {
	if !(o.minArea > 0 && o.minArea <= 1) {
		return fmt.Errorf("-min-area must be in (0, 1], got %v", o.minArea)
	}
	if o.limit < 0 {
		return fmt.Errorf("-limit must not be negative, got %d", o.limit)
	}
	if o.workers < 1 {
		return fmt.Errorf("-workers must be at least 1, got %d", o.workers)
	}
	return nil
}
