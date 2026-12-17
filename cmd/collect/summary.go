package main

import (
	"fmt"
	"io"
	"maps"
	"slices"

	"deskwatch/internal/dataset"
)

// summary lists how many frames each label has, so you can see whether the
// classes are balanced. With far more "yes" than "no" frames, a network can
// score well by always answering "yes".
func summary(out io.Writer, root string) error {
	counts, err := dataset.Count(root)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Frames in %s:\n", root)
	for _, label := range slices.Sorted(maps.Keys(counts)) {
		fmt.Fprintf(out, "  %-12s %5d\n", label, counts[label])
	}
	return nil
}
