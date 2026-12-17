package main

import (
	"errors"
	"flag"
	"fmt"
	"strings"
)

func parseFlags() options {
	o := defaults()
	roots := strings.Join(o.roots, ",")
	flag.StringVar(&roots, "data", roots, "comma-separated data folders")
	flag.StringVar(&o.task, "task", o.task, "task folder inside each data folder")
	flag.IntVar(&o.epochs, "epochs", o.epochs, "passes over the training frames")
	flag.Float64Var(&o.cfg.LearningRate, "lr", o.cfg.LearningRate, "learning rate")
	flag.IntVar(&o.cfg.BatchSize, "batch", o.cfg.BatchSize, "frames per weight update")
	flag.BoolVar(&o.cfg.Flip, "flip", o.cfg.Flip, "mirror training frames at random")
	flag.IntVar(&o.cfg.Workers, "workers", o.cfg.Workers, "frames processed at the same time")
	flag.Float64Var(&o.valFraction, "val", o.valFraction, "fraction of frames kept for validation")
	flag.Uint64Var(&o.seed, "seed", o.seed, "random seed; the same seed repeats a run exactly")
	flag.StringVar(&o.out, "out", o.out, "model file to write")
	flag.Parse()
	o.roots = strings.Split(roots, ",")
	return o
}

// validate checks the options that the packages below do not.
func (o options) validate() error {
	if len(o.roots) == 0 || o.roots[0] == "" {
		return errors.New("-data needs at least one folder")
	}
	if o.epochs < 1 {
		return fmt.Errorf("-epochs must be at least 1, got %d", o.epochs)
	}
	if !(o.valFraction > 0 && o.valFraction < 1) {
		return fmt.Errorf("-val must be between 0 and 1, got %v", o.valFraction)
	}
	if o.out == "" {
		return errors.New("-out must not be empty")
	}
	return nil
}
