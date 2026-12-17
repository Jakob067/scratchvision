package main

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCountdown(t *testing.T) {
	var out strings.Builder
	if err := countdown(context.Background(), &out, 3, time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if want := "3… 2… 1… \n"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestCountdownCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out strings.Builder
	if err := countdown(ctx, &out, 3, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
}
