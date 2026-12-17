package ffmpeg

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"testing"
	"testing/iotest"
)

func TestReadFrame(t *testing.T) {
	// Two 3x2 frames, delivered one byte at a time.
	r := iotest.OneByteReader(bytes.NewReader([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}))
	for _, want := range [][]byte{{1, 2, 3, 4, 5, 6}, {7, 8, 9, 10, 11, 12}} {
		img, err := readFrame(r, 3, 2)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(img.Pix, want) {
			t.Errorf("got %v, want %v", img.Pix, want)
		}
	}
}

func TestReadFrameEnd(t *testing.T) {
	if _, err := readFrame(bytes.NewReader(nil), 3, 2); err != io.EOF {
		t.Errorf("empty stream: got %v, want io.EOF", err)
	}
	_, err := readFrame(bytes.NewReader([]byte{1, 2}), 3, 2)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("short stream: got %v, want io.ErrUnexpectedEOF", err)
	}
}
