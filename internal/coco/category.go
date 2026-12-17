package coco

import "fmt"

// CategoryID returns the id of the category with the given name. Looking it
// up instead of hard-coding 1 for "person" keeps the code correct for any
// annotation file.
func (d *Dataset) CategoryID(name string) (int, error) {
	for _, c := range d.Categories {
		if c.Name == name {
			return c.ID, nil
		}
	}
	return 0, fmt.Errorf("coco: no category %q", name)
}
