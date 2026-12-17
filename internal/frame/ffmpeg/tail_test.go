package ffmpeg

import "testing"

func TestTail(t *testing.T) {
	b := &tail{max: 4}
	b.Write([]byte("ab"))
	b.Write([]byte("cdef"))
	if got := b.String(); got != "cdef" {
		t.Errorf("got %q, want %q", got, "cdef")
	}
}
