package dataset

import (
	"fmt"
	"image"
	"image/png"
	"os"

	"deskwatch/internal/imgutil"
	"deskwatch/internal/tensor"
)

// The network sees frames at 72×40 pixels. That keeps the 16:9 shape of the
// webcam, so people are not squeezed, and it can be halved three times by
// pooling, down to 9×5.
const (
	InputWidth  = 72
	InputHeight = 40
)

// Input turns a 16:9 grayscale frame into network input of shape
// [1, 40, 72]. Pixel values are mapped from 0…255 to −0.5…+0.5: networks
// learn more easily from inputs centred on 0.
func Input(img *image.Gray) (*tensor.Tensor, error) {
	small, err := imgutil.Resize(img, InputWidth, InputHeight)
	if err != nil {
		return nil, err
	}
	t := tensor.New(1, InputHeight, InputWidth)
	for i, p := range small.Pix {
		t.Data[i] = float64(p)/255 - 0.5
	}
	return t, nil
}

// Load reads a frame from disk as network input.
func Load(path string) (*tensor.Tensor, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("dataset: %w", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("dataset: %s: %w", path, err)
	}
	g, ok := img.(*image.Gray)
	if !ok {
		g = imgutil.Gray(img)
	}
	return Input(g)
}
