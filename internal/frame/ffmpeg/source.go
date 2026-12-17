package ffmpeg

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"deskwatch/internal/frame"
)

var _ frame.Source = (*Source)(nil)

var errClosed = errors.New("ffmpeg: source closed")

// Source reads frames from a running ffmpeg process.
type Source struct {
	cmd    *exec.Cmd
	stderr *tail

	latest chan *image.Gray // holds at most the newest unread frame
	done   chan struct{}    // closed when the read loop has ended
	err    error            // why it ended; read only after done is closed

	close  sync.Once
	closed chan struct{}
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
	stderr := &tail{max: 2048}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("ffmpeg: start: %w", err)
	}
	s := &Source{
		cmd:    cmd,
		stderr: stderr,
		latest: make(chan *image.Gray, 1),
		done:   make(chan struct{}),
		closed: make(chan struct{}),
	}
	go s.readLoop(stdout, width, height)
	return s, nil
}

// readLoop drains the pipe as fast as ffmpeg fills it. If the caller is slower
// than the camera, old frames are dropped instead of queuing up, so detection
// never lags behind what is happening now.
func (s *Source) readLoop(r io.Reader, width, height int) {
	defer close(s.done)
	for {
		img, err := readFrame(r, width, height)
		if err != nil {
			s.err = s.fail(err)
			return
		}
		select {
		case <-s.latest: // discard the unread frame
		default:
		}
		s.latest <- img // cannot block: this is the only sender
	}
}

// fail explains a read error with what the process reported. Wait must come
// first: it guarantees that stderr has been copied completely.
func (s *Source) fail(readErr error) error {
	if err := s.cmd.Wait(); err != nil {
		return fmt.Errorf("ffmpeg: %w: %s", err, strings.TrimSpace(s.stderr.String()))
	}
	return readErr
}

// Next returns the newest unread frame, waiting for one if necessary.
func (s *Source) Next(ctx context.Context) (*image.Gray, error) {
	select {
	case <-s.closed:
		return nil, errClosed
	default:
	}
	select {
	case img := <-s.latest:
		return img, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-s.done:
		// Deliver a last frame that arrived before the end.
		select {
		case img := <-s.latest:
			return img, nil
		default:
			return nil, s.err
		}
	}
}

// Close stops the process and waits for it to exit. It is safe to call twice.
func (s *Source) Close() error {
	var err error
	s.close.Do(func() {
		close(s.closed)
		if kerr := s.cmd.Process.Kill(); kerr != nil && !errors.Is(kerr, os.ErrProcessDone) {
			err = fmt.Errorf("ffmpeg: kill: %w", kerr)
			return
		}
		<-s.done // the read loop reaps the process
	})
	return err
}
