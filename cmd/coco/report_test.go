package main

import (
	"strings"
	"testing"
	"time"

	"deskwatch/internal/coco"
)

func TestProgress(t *testing.T) {
	var out strings.Builder
	p := progress(&out, 250)
	for done := 1; done <= 250; done++ {
		p(done)
	}
	if want := "\rconverted 100/250\rconverted 200/250\rconverted 250/250"; out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestReport(t *testing.T) {
	var out strings.Builder
	report(&out, map[coco.Label]int{coco.Person: 3, coco.NoPerson: 2, coco.Unclear: 1}, 1500*time.Millisecond)
	want := "\nDone in 1.5s:\n" +
		"  person/yes       3\n" +
		"  person/no        2\n" +
		"  skipped          1  (only people too small to count)\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}
