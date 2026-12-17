package dataset

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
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

// Save writes img as a PNG file named after the time and returns its path.
// PNG is lossless, so training sees exactly what the camera delivered, and
// any image viewer can open it. Save is not safe for concurrent use.
func (w *Writer) Save(img image.Image) (string, error) {
	f, path, err := w.create()
	if err != nil {
		return "", err
	}
	if err := encode(f, img); err != nil {
		os.Remove(path)
		return "", err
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

// SaveAs writes img as name.png unless that file exists, and reports whether
// it wrote it. Running a conversion again therefore only adds what is
// missing. SaveAs is safe for concurrent use.
//
// The image is written to a temporary file first and then linked to its
// name. A run that is killed halfway leaves no broken name.png behind that a
// later run would mistake for a finished one.
func (w *Writer) SaveAs(name string, img image.Image) (bool, error) {
	if name == "" || strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\`) {
		return false, fmt.Errorf("dataset: invalid file name %q", name)
	}
	tmp, err := os.CreateTemp(w.dir, ".partial-*")
	if err != nil {
		return false, fmt.Errorf("dataset: %w", err)
	}
	defer os.Remove(tmp.Name())
	if err := encode(tmp, img); err != nil {
		return false, err
	}
	// Unlike a rename, a link fails if the target exists.
	err = os.Link(tmp.Name(), filepath.Join(w.dir, name+".png"))
	if errors.Is(err, os.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("dataset: %w", err)
	}
	return true, nil
}

// encode writes img as PNG and closes f.
func encode(f *os.File, img image.Image) error {
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return fmt.Errorf("dataset: encode %s: %w", f.Name(), err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("dataset: %w", err)
	}
	return nil
}
