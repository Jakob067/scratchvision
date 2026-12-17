package coco

import "image"

// Box is an axis-aligned rectangle in pixels, from (X0, Y0) up to (X1, Y1).
type Box struct{ X0, Y0, X1, Y1 float64 }

// Area is zero for an empty box.
func (b Box) Area() float64 {
	if b.X1 <= b.X0 || b.Y1 <= b.Y0 {
		return 0
	}
	return (b.X1 - b.X0) * (b.Y1 - b.Y0)
}

// Box converts COCO's x, y, width, height into a Box.
func (a Annotation) Box() Box {
	x, y, w, h := a.BBox[0], a.BBox[1], a.BBox[2], a.BBox[3]
	return Box{x, y, x + w, y + h}
}

// BoxesByImage collects the boxes of one category for every image id.
func (d *Dataset) BoxesByImage(categoryID int) map[int][]Box {
	boxes := map[int][]Box{}
	for _, a := range d.Annotations {
		if a.CategoryID == categoryID {
			boxes[a.ImageID] = append(boxes[a.ImageID], a.Box())
		}
	}
	return boxes
}

// Label is the verdict for one picture.
type Label int

const (
	NoPerson Label = iota
	Person
	Unclear // only people too small to count
)

func (l Label) String() string {
	switch l {
	case NoPerson:
		return "no person"
	case Person:
		return "person"
	case Unclear:
		return "unclear"
	}
	return "invalid label"
}

// Classify decides whether a picture of the given area shows a person. A
// person counts only if their box covers at least minFraction of the
// picture: people far in the background are a few pixels in size, and a
// small network cannot tell them apart from noise. Pictures with only such
// people are Unclear rather than NoPerson, so that no training example
// claims "there is nobody here" while somebody is.
func Classify(people []Box, area, minFraction float64) Label {
	if len(people) == 0 {
		return NoPerson
	}
	for _, b := range people {
		if b.Area() >= minFraction*area {
			return Person
		}
	}
	return Unclear
}

// Intersect returns the part of b that lies inside c. It is empty (Area 0) if
// they do not overlap.
func (b Box) Intersect(c Box) Box {
	return Box{max(b.X0, c.X0), max(b.Y0, c.Y0), min(b.X1, c.X1), min(b.Y1, c.Y1)}
}

// ClassifyCrop labels the part of a picture inside crop. Boxes are clipped
// to the crop first: a person who is cut away no longer counts, and one who
// is half cut away counts with the visible half.
func ClassifyCrop(people []Box, crop image.Rectangle, minFraction float64) Label {
	c := Box{float64(crop.Min.X), float64(crop.Min.Y), float64(crop.Max.X), float64(crop.Max.Y)}
	var inside []Box
	for _, b := range people {
		if in := b.Intersect(c); in.Area() > 0 {
			inside = append(inside, in)
		}
	}
	return Classify(inside, c.Area(), minFraction)
}
