package ffmpeg

import (
	"slices"
	"testing"
)

func TestArgs(t *testing.T) {
	got := args(Config{Device: "1", Width: 64, Height: 48, FPS: 10})
	for _, want := range []string{"1:none", "fps=10,scale=64:48,format=gray", "pipe:1"} {
		if !slices.Contains(got, want) {
			t.Errorf("args %q lack %q", got, want)
		}
	}
}
