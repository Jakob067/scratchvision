package ffmpeg

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"deskwatch/internal/frame"
)

var _ frame.Source = (*Source)(nil)

// Source reads frames from a running ffmpeg process.
type Source struct {
	cmd    *exec.Cmd
	stdout io.ReadCloser
	width  int
	height int
	close  sync.Once
}

// Open starts ffmpeg for the given camera. The process is stopped when ctx is
// cancelled or Close is called.
func Open(ctx context.Context, cfg Config) (*Source, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "ffmpeg", args(cfg)...)
	// Ask ffmpeg to exit so it can release the camera; kill it if it hangs.
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = 2 * time.Second
	return start(cmd, cfg.Width, cfg.Height)
}

// start is separate from Open so tests can run a fake process.
func start(cmd *exec.Cmd, width, height int) (*Source, error) {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("ffmpeg: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("ffmpeg: start: %w", err)
	}
	return &Source{cmd: cmd, stdout: stdout, width: width, height: height}, nil
}

// Next returns the next frame from the process.
func (s *Source) Next(ctx context.Context) (*image.Gray, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return readFrame(s.stdout, s.width, s.height)
}

// Close stops the process and waits for it to exit. It is safe to call twice.
func (s *Source) Close() error {
	var err error
	s.close.Do(func() {
		if kerr := s.cmd.Process.Kill(); kerr != nil && !errors.Is(kerr, os.ErrProcessDone) {
			err = fmt.Errorf("ffmpeg: kill: %w", kerr)
			return
		}
		s.cmd.Wait() // reports the kill we just asked for
	})
	return err
}
