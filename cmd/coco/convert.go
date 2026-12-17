package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"

	"deskwatch/internal/coco"
	"deskwatch/internal/dataset"
	"deskwatch/internal/imgutil"
)

// Frames get the same size as the webcam frames, so that the detectors
// cannot tell COCO photos from webcam pictures by their shape.
const (
	frameWidth  = 320
	frameHeight = 180
)

// folders maps a verdict to its dataset label. Unclear pictures are skipped.
var folders = map[coco.Label]string{
	coco.Person:   "person/yes",
	coco.NoPerson: "person/no",
}

// job is one photo and the person boxes in it.
type job struct {
	file   string
	people []coco.Box
}

// jobs lists the photos to convert, at most limit of them if limit > 0.
func jobs(ds *coco.Dataset, limit int) ([]job, error) {
	person, err := ds.CategoryID("person")
	if err != nil {
		return nil, err
	}
	boxes := ds.BoxesByImage(person)
	var js []job
	for _, img := range ds.Images {
		if limit > 0 && len(js) == limit {
			break
		}
		// The name comes from a downloaded file: refuse anything that
		// could point outside the image folder.
		if img.FileName == "" || filepath.Base(img.FileName) != img.FileName {
			return nil, fmt.Errorf("invalid file name %q in annotations", img.FileName)
		}
		js = append(js, job{img.FileName, boxes[img.ID]})
	}
	return js, nil
}

// converter turns COCO photos into training frames.
type converter struct {
	images      string // folder of the JPEG photos
	minFraction float64
	writers     map[coco.Label]*dataset.Writer
}

func newConverter(images, out string, minFraction float64) (*converter, error) {
	c := &converter{images: images, minFraction: minFraction, writers: map[coco.Label]*dataset.Writer{}}
	for label, folder := range folders {
		w, err := dataset.NewWriter(out, folder)
		if err != nil {
			return nil, err
		}
		c.writers[label] = w
	}
	return c, nil
}

// convert reads one photo, crops it to 16:9, labels the crop, shrinks it and
// saves it. It is safe for concurrent use.
func (c *converter) convert(j job) (coco.Label, error) {
	f, err := os.Open(filepath.Join(c.images, j.file))
	if err != nil {
		return 0, err
	}
	defer f.Close()
	photo, err := jpeg.Decode(f)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", j.file, err)
	}

	gray := imgutil.Gray(photo)
	crop := imgutil.CenterCrop(gray.Bounds(), frameWidth, frameHeight)
	label := coco.ClassifyCrop(j.people, crop, c.minFraction)
	if label == coco.Unclear {
		return label, nil
	}
	frame, err := imgutil.Resize(gray.SubImage(crop).(*image.Gray), frameWidth, frameHeight)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", j.file, err)
	}
	// Keeping COCO's number in the name lets you look up the photo and its
	// licence later.
	name := strings.TrimSuffix(j.file, filepath.Ext(j.file))
	if _, err := c.writers[label].SaveAs(name, frame); err != nil {
		return 0, err
	}
	return label, nil
}
