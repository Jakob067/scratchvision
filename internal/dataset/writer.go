package dataset

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

// Writer saves frames as PNG files in the folder of one label. The folder is
// the label: no separate list of labels is needed, and a wrongly labelled
// image can be fixed by moving it in Finder.
type Writer struct {
	dir string // root/label
	now func() time.Time
	n   int // frames saved so far, part of the file name
}

// NewWriter creates the folder for label below root.
func NewWriter(root, label string) (*Writer, error) {
	if err := ValidateLabel(label); err != nil {
		return nil, err
	}
	dir := filepath.Join(root, filepath.FromSlash(label))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("dataset: %w", err)
	}
	return &Writer{dir: dir, now: time.Now}, nil
}

// Save writes img as a PNG file and returns its path. PNG is lossless, so
// training sees exactly what the camera delivered, and any image viewer can
// open it.
func (w *Writer) Save(img image.Image) (string, error) {
	f, path, err := w.create()
	if err != nil {
		return "", err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		os.Remove(path)
		return "", fmt.Errorf("dataset: encode %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return "", fmt.Errorf("dataset: %w", err)
	}
	return path, nil
}

// create opens a new file named after the time and a counter. O_EXCL makes
// the open fail if the file exists, so an earlier run started in the same
// second is never overwritten: the counter simply moves on.
func (w *Writer) create() (*os.File, string, error) {
	stamp := w.now().Format("20060102-150405")
	for {
		w.n++
		path := filepath.Join(w.dir, fmt.Sprintf("%s-%04d.png", stamp, w.n))
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return nil, "", fmt.Errorf("dataset: %w", err)
		}
		return f, path, nil
	}
}
