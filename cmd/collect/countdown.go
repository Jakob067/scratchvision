package main

import (
	"context"
	"fmt"
	"io"
	"time"
)

// countdown gives you time to get into position before recording starts. The
// camera warms up meanwhile, since the source is already open.
func countdown(ctx context.Context, out io.Writer, from int, tick time.Duration) error {
	for i := from; i > 0; i-- {
		fmt.Fprintf(out, "%d… ", i)
		if err := sleep(ctx, tick); err != nil {
			fmt.Fprintln(out)
			return err
		}
	}
	fmt.Fprintln(out)
	return nil
}
