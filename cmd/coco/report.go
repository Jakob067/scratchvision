package main

import (
	"fmt"
	"io"
	"time"

	"deskwatch/internal/coco"
)

// progress returns a function that shows "converted 1200/5000" in place.
// Printing only every 100 photos keeps the terminal from slowing the work.
func progress(out io.Writer, total int) func(done int) {
	return func(done int) {
		if done%100 == 0 || done == total {
			fmt.Fprintf(out, "\rconverted %d/%d", done, total)
		}
	}
}

// report summarises a conversion.
func report(out io.Writer, counts map[coco.Label]int, took time.Duration) {
	fmt.Fprintf(out, "\nDone in %v:\n", took.Round(time.Millisecond))
	fmt.Fprintf(out, "  %-12s %5d\n", folders[coco.Person], counts[coco.Person])
	fmt.Fprintf(out, "  %-12s %5d\n", folders[coco.NoPerson], counts[coco.NoPerson])
	fmt.Fprintf(out, "  %-12s %5d  (only people too small to count)\n", "skipped", counts[coco.Unclear])
}
