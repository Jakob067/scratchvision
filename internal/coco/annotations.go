// Package coco reads the COCO object detection dataset: photos with labelled
// boxes around objects such as people.
package coco

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// Image is one photo of the dataset.
type Image struct {
	ID       int    `json:"id"`
	FileName string `json:"file_name"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	License  int    `json:"license"`
}

// Annotation marks one object in a photo.
type Annotation struct {
	ImageID    int        `json:"image_id"`
	CategoryID int        `json:"category_id"`
	BBox       [4]float64 `json:"bbox"` // x, y, width, height in pixels
}

// Category is a kind of object, such as "person" or "dog".
type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Dataset holds the parts of an annotation file that deskwatch needs. The
// files contain much more (segmentation outlines, captions, licences); the
// JSON decoder skips every field that has no matching struct field.
type Dataset struct {
	Images      []Image      `json:"images"`
	Annotations []Annotation `json:"annotations"`
	Categories  []Category   `json:"categories"`
}

// Load reads an annotation file such as instances_val2017.json.
func Load(path string) (*Dataset, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("coco: %w", err)
	}
	defer f.Close()
	return Decode(f)
}

// Decode reads annotations in COCO's JSON format.
func Decode(r io.Reader) (*Dataset, error) {
	var d Dataset
	if err := json.NewDecoder(r).Decode(&d); err != nil {
		return nil, fmt.Errorf("coco: %w", err)
	}
	return &d, nil
}
