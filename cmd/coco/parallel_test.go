package main

import (
	"errors"
	"sync/atomic"
	"testing"

	"deskwatch/internal/coco"
)

func TestConvertAll(t *testing.T) {
	js := make([]job, 100)
	for i := range js {
		js[i].people = make([]coco.Box, i%2) // odd jobs have a person
	}
	var last int
	counts, err := convertAll(js, 4, func(j job) (coco.Label, error) {
		if len(j.people) > 0 {
			return coco.Person, nil
		}
		return coco.NoPerson, nil
	}, func(done int) { last = done })
	if err != nil {
		t.Fatal(err)
	}
	if counts[coco.Person] != 50 || counts[coco.NoPerson] != 50 {
		t.Errorf("got %v, want 50 of each", counts)
	}
	if last != 100 {
		t.Errorf("last progress %d, want 100", last)
	}
}

func TestConvertAllStopsOnError(t *testing.T) {
	broken := errors.New("broken photo")
	var calls atomic.Int64
	_, err := convertAll(make([]job, 10000), 2, func(job) (coco.Label, error) {
		calls.Add(1)
		return 0, broken
	}, nil)
	if !errors.Is(err, broken) {
		t.Errorf("got %v, want %v", err, broken)
	}
	if n := calls.Load(); n >= 10000 {
		t.Errorf("converted all %d jobs despite the error", n)
	}
}
