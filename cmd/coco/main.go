// Command coco converts COCO photos into person / no person training frames
// in the same format as the webcam frames.
package main

import (
	"fmt"
	"os"
	"time"

	"deskwatch/internal/coco"
)

func main() {
	if err := run(parseFlags()); err != nil {
		fmt.Fprintln(os.Stderr, "coco:", err)
		os.Exit(1)
	}
}

func run(o options) error {
	if err := o.validate(); err != nil {
		return err
	}
	ds, err := coco.Load(o.annotations)
	if err != nil {
		return err
	}
	js, err := jobs(ds, o.limit)
	if err != nil {
		return err
	}
	c, err := newConverter(o.images, o.out, o.minArea)
	if err != nil {
		return err
	}
	start := time.Now()
	counts, err := convertAll(js, o.workers, c.convert, progress(os.Stdout, len(js)))
	if err != nil {
		fmt.Println()
		return err
	}
	report(os.Stdout, counts, time.Since(start))
	return nil
}
