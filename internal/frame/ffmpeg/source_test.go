package ffmpeg

import (
	"context"
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestMain lets the test binary act as a fake ffmpeg, so the tests need
// neither ffmpeg nor a camera.
func TestMain(m *testing.M) {
	switch os.Getenv("FAKE_FFMPEG") {
	case "":
		os.Exit(m.Run())
	case "stream": // two 2x2 frames, then keep running
		os.Stdout.Write([]byte{1, 1, 1, 1, 2, 2, 2, 2})
		time.Sleep(time.Minute)
	}
}

func fake(mode string) *exec.Cmd {
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "FAKE_FFMPEG="+mode)
	return cmd
}

func TestSourceReadsFromProcess(t *testing.T) {
	s, err := start(fake("stream"), 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	img, err := s.Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if img.Pix[0] != 1 {
		t.Errorf("first pixel = %d, want 1", img.Pix[0])
	}
}

func TestSourceCloseTwice(t *testing.T) {
	s, err := start(fake("stream"), 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
