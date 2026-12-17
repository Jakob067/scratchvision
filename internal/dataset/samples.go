package dataset

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Classes of a yes/no task such as person / no person. They are the index
// of the network output that stands for the answer.
const (
	No  = 0
	Yes = 1
)

// Sample is one labelled frame on disk.
type Sample struct {
	Path  string
	Class int
}

// List returns the frames in root/task/no and root/task/yes, for example
// data/coco/person/yes. They come sorted by path, so every run sees them in
// the same order. A missing folder holds no frames.
func List(root, task string) ([]Sample, error) {
	if err := ValidateLabel(task); err != nil {
		return nil, err
	}
	var samples []Sample
	for _, c := range []struct {
		dir   string
		class int
	}{{"no", No}, {"yes", Yes}} {
		dir := filepath.Join(root, filepath.FromSlash(task), c.dir)
		entries, err := os.ReadDir(dir) // sorted by name
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("dataset: %w", err)
		}
		for _, e := range entries {
			if e.IsDir() || filepath.Ext(e.Name()) != ".png" {
				continue
			}
			samples = append(samples, Sample{Path: filepath.Join(dir, e.Name()), Class: c.class})
		}
	}
	return samples, nil
}
