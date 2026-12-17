package main

import (
	"sync"

	"deskwatch/internal/coco"
)

type result struct {
	label coco.Label
	err   error
}

// convertAll runs convert for every job on a pool of workers. Decoding and
// shrinking a photo keeps one CPU core busy, and the photos do not depend
// on each other, so with one worker per core the work is split across the
// whole processor.
//
// It stops handing out jobs after the first error and returns that error
// together with the counts of the photos converted so far. If progress is
// not nil, it is called after every finished job.
func convertAll(jobs []job, workers int, convert func(job) (coco.Label, error), progress func(done int)) (map[coco.Label]int, error) {
	next := make(chan job)       // jobs waiting for a worker
	results := make(chan result) // finished jobs
	quit := make(chan struct{})  // closed on the first error

	go func() { // hand out jobs until done or told to quit
		defer close(next)
		for _, j := range jobs {
			select {
			case next <- j:
			case <-quit:
				return
			}
		}
	}()

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for j := range next {
				label, err := convert(j)
				results <- result{label, err}
			}
		})
	}
	go func() { // results is closed once every worker has finished
		wg.Wait()
		close(results)
	}()

	// Only this goroutine touches counts, so it needs no lock.
	counts := map[coco.Label]int{}
	var first error
	done := 0
	for r := range results {
		done++
		if progress != nil {
			progress(done)
		}
		if r.err != nil {
			if first == nil {
				first = r.err
				close(quit)
			}
			continue
		}
		counts[r.label]++
	}
	return counts, first
}
