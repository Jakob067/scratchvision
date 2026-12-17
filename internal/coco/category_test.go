package coco

import (
	"strings"
	"testing"
)

func TestCategoryID(t *testing.T) {
	d, err := Decode(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if id, err := d.CategoryID("dog"); err != nil || id != 18 {
		t.Errorf("dog: got %d, %v; want 18", id, err)
	}
	if _, err := d.CategoryID("unicorn"); err == nil {
		t.Error("unicorn: want error")
	}
}
