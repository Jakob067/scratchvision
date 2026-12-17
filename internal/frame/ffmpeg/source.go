package ffmpeg

import (
	"context"
	"fmt"
	"image"
	"io"
	"os/exec"

	"deskwatch/internal/frame"
)

var _ frame.Source = (*Source)(nil)

// Source reads frames from a running ffmpeg process.
type Source struct {
	cmd    *exec.Cmd
	stdout io.ReadCloser
	width  int
	height int
}

// Open starts ffmpeg for the given camera.
func Open(cfg Config) (*Source, error) {
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return start(exec.Command("ffmpeg", args(cfg)...), cfg.Width, cfg.Height)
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

// Close stops the process.
func (s *Source) Close() error {
	if err := s.cmd.Process.Kill(); err != nil {
		return fmt.Errorf("ffmpeg: kill: %w", err)
	}
	s.cmd.Wait() // reports the kill we just asked for
	return nil
}
