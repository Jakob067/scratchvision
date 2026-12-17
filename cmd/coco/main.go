// Command coco converts COCO photos into person / no person training frames
// in the same format as the webcam frames.
package main

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"deskwatch/internal/coco"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "coco:", err)
		os.Exit(1)
	}
}

func run() error {
	ds, err := coco.Load("data/raw/coco/annotations/instances_val2017.json")
	if err != nil {
		return err
	}
	js, err := jobs(ds, 0)
	if err != nil {
		return err
	}
	c, err := newConverter("data/raw/coco/val2017", "data/coco", 0.005)
	if err != nil {
		return err
	}
	start := time.Now()
	counts, err := convertAll(js, runtime.NumCPU(), c.convert, progress(os.Stdout, len(js)))
	if err != nil {
		fmt.Println()
		return err
	}
	report(os.Stdout, counts, time.Since(start))
	return nil
}
