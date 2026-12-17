package ffmpeg

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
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
	case "finish": // two 2x2 frames, then exit successfully
		os.Stdout.Write([]byte{1, 1, 1, 1, 2, 2, 2, 2})
	case "fail":
		os.Stderr.WriteString("no such camera\n")
		os.Exit(1)
	}
}

func startFake(t *testing.T, mode string) *Source {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "FAKE_FFMPEG="+mode)
	s, err := start(cmd, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestSourceKeepsOnlyNewestFrame(t *testing.T) {
	s := startFake(t, "finish")
	<-s.done // both frames have been read before we ask for one

	img, err := s.Next(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if img.Pix[0] != 2 {
		t.Errorf("first pixel = %d, want 2 (the newest frame)", img.Pix[0])
	}
	if _, err := s.Next(context.Background()); !errors.Is(err, io.EOF) {
		t.Errorf("got %v, want io.EOF", err)
	}
}

func TestSourceNextHonoursContext(t *testing.T) {
	s := startFake(t, "stream")
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var err error
	for err == nil { // consume frames until the stream goes quiet
		_, err = s.Next(ctx)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v, want deadline exceeded", err)
	}
}

func TestSourceClose(t *testing.T) {
	s := startFake(t, "stream")
	for range 2 {
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Next(context.Background()); !errors.Is(err, errClosed) {
		t.Errorf("got %v, want errClosed", err)
	}
}

func TestSourceReportsStderr(t *testing.T) {
	s := startFake(t, "fail")
	_, err := s.Next(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no such camera") {
		t.Errorf("got %v, want the stderr message", err)
	}
}
