package dataset

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
)

// Count returns how many PNG files each label folder below root holds. Labels
// are written with '/', as on the command line. A missing root holds nothing.
func Count(root string) (map[string]int, error) {
	counts := map[string]int{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".png" {
			return nil
		}
		label, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		counts[filepath.ToSlash(label)]++
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return counts, nil
	}
	if err != nil {
		return nil, fmt.Errorf("dataset: %w", err)
	}
	return counts, nil
}
