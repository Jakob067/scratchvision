package main

import (
	"sync"

	"deskwatch/internal/dataset"
	"deskwatch/internal/train"
)

// source is one data folder, such as data/coco, split into training and
// validation examples.
type source struct {
	root       string
	train, val []train.Example
}

// loadSource lists the frames of task below root, splits them and loads
// them into memory. A few thousand small frames fit easily, and training
// then reads no file twice.
func loadSource(root, task string, valFraction float64, seed uint64, workers int) (source, error) {
	samples, err := dataset.List(root, task)
	if err != nil {
		return source{}, err
	}
	trainSamples, valSamples := dataset.Split(samples, valFraction, seed)
	src := source{root: root}
	if src.train, err = loadAll(trainSamples, workers); err != nil {
		return source{}, err
	}
	if src.val, err = loadAll(valSamples, workers); err != nil {
		return source{}, err
	}
	return src, nil
}

// loadAll decodes the frames in parallel; each worker fills its own slots
// of the result, so they need no lock.
func loadAll(samples []dataset.Sample, workers int) ([]train.Example, error) {
	exs := make([]train.Example, len(samples))
	errs := make([]error, len(samples))
	var wg sync.WaitGroup
	for w := range min(workers, len(samples)) {
		wg.Go(func() {
			for i := w; i < len(samples); i += workers {
				x, err := dataset.Load(samples[i].Path)
				exs[i], errs[i] = train.Example{X: x, Class: samples[i].Class}, err
			}
		})
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}
	return exs, nil
}

// count returns how many examples of each class there are.
func count(exs []train.Example) (no, yes int) {
	for _, ex := range exs {
		if ex.Class == dataset.Yes {
			yes++
		} else {
			no++
		}
	}
	return no, yes
}
