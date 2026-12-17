package coco

import (
	"strings"
	"testing"
)

// sample is a tiny annotation file in COCO's format, with an extra field
// ("segmentation") that the decoder must skip.
const sample = `{
	"images": [
		{"id": 1, "file_name": "000000000001.jpg", "width": 640, "height": 480, "license": 4},
		{"id": 2, "file_name": "000000000002.jpg", "width": 480, "height": 640, "license": 1}
	],
	"annotations": [
		{"image_id": 1, "category_id": 1, "bbox": [10, 20, 100, 200], "segmentation": [[1, 2, 3]]},
		{"image_id": 1, "category_id": 18, "bbox": [0, 0, 5, 5]}
	],
	"categories": [{"id": 1, "name": "person"}, {"id": 18, "name": "dog"}]
}`

func TestDecode(t *testing.T) {
	d, err := Decode(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Images) != 2 || len(d.Annotations) != 2 || len(d.Categories) != 2 {
		t.Fatalf("got %d images, %d annotations, %d categories", len(d.Images), len(d.Annotations), len(d.Categories))
	}
	if got := d.Images[0]; got.FileName != "000000000001.jpg" || got.Width != 640 || got.License != 4 {
		t.Errorf("image: %+v", got)
	}
	if got := d.Annotations[0].BBox; got != [4]float64{10, 20, 100, 200} {
		t.Errorf("bbox: %v", got)
	}
}

func TestDecodeInvalid(t *testing.T) {
	if _, err := Decode(strings.NewReader("{")); err == nil {
		t.Error("want error")
	}
}
