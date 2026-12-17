package ffmpeg

import "fmt"

// args builds the ffmpeg command line: capture from the camera, then write
// raw 8-bit grayscale pixels to stdout. Raw video needs no decoding in Go,
// and every frame has exactly Width*Height bytes.
func args(c Config) []string {
	return []string{
		"-hide_banner", "-loglevel", "error", "-nostdin",
		"-f", "avfoundation",
		// Capture settings the built-in camera supports. The fps filter
		// below reduces the rate afterwards.
		"-framerate", "30", "-pixel_format", "uyvy422",
		"-i", c.Device + ":none", // video only, no microphone
		"-vf", fmt.Sprintf("fps=%d,scale=%d:%d,format=gray", c.FPS, c.Width, c.Height),
		"-f", "rawvideo", "-pix_fmt", "gray",
		"pipe:1",
	}
}
