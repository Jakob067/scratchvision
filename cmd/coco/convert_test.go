package main

import (
	"image"
	"image/jpeg"
	_ "image/png" // lets image.DecodeConfig read the frames
	"os"
	"path/filepath"
	"strings"
	"testing"

	"deskwatch/internal/coco"
	"deskwatch/internal/dataset"
)

// writePhoto stores a flat 640x480 JPEG and returns its folder.
func writePhoto(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := jpeg.Encode(f, image.NewGray(image.Rect(0, 0, 640, 480)), nil); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestConvert(t *testing.T) {
	images := writePhoto(t, "000000000001.jpg")
	tests := []struct {
		name   string
		people []coco.Box
		want   coco.Label
		folder string
	}{
		{"person", []coco.Box{{X0: 100, Y0: 100, X1: 200, Y1: 300}}, coco.Person, "person/yes"},
		{"nobody", nil, coco.NoPerson, "person/no"},
		{"tiny person", []coco.Box{{X0: 100, Y0: 100, X1: 105, Y1: 105}}, coco.Unclear, ""},
	}
	for _, tt := range tests {
		out := t.TempDir()
		c, err := newConverter(images, out, 0.005)
		if err != nil {
			t.Fatal(err)
		}
		label, err := c.convert(job{"000000000001.jpg", tt.people})
		if err != nil || label != tt.want {
			t.Errorf("%s: got %v, %v; want %v", tt.name, label, err, tt.want)
			continue
		}
		counts, err := dataset.Count(out)
		if err != nil {
			t.Fatal(err)
		}
		total := 0
		for _, n := range counts {
			total += n
		}
		if tt.folder == "" && total != 0 || tt.folder != "" && (total != 1 || counts[tt.folder] != 1) {
			t.Errorf("%s: frames on disk %v, want one in %q", tt.name, counts, tt.folder)
		}
	}
}

func TestConvertFrameSize(t *testing.T) {
	images := writePhoto(t, "a.jpg")
	out := t.TempDir()
	c, err := newConverter(images, out, 0.005)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.convert(job{file: "a.jpg"}); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(out, "person", "no", "a.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != frameWidth || cfg.Height != frameHeight {
		t.Errorf("frame is %dx%d, want %dx%d", cfg.Width, cfg.Height, frameWidth, frameHeight)
	}
}

func TestJobsRejectsPathInFileName(t *testing.T) {
	ds, err := coco.Decode(strings.NewReader(`{
		"images": [{"id": 1, "file_name": "../secret.jpg"}],
		"categories": [{"id": 1, "name": "person"}]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jobs(ds, 0); err == nil {
		t.Error("want error")
	}
}
