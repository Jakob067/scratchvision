// Command train teaches the person network from labelled frames and saves
// the best weights to a model file.
package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"time"

	"deskwatch/internal/model"
	"deskwatch/internal/nn"
	"deskwatch/internal/train"
)

func main() {
	if err := run(parseFlags()); err != nil {
		fmt.Fprintln(os.Stderr, "train:", err)
		os.Exit(1)
	}
}

// options holds the settings of a training run.
type options struct {
	roots       []string
	task        string
	epochs      int
	valFraction float64
	seed        uint64
	out         string
	cfg         train.Config
}

func defaults() options {
	return options{
		roots:       []string{"data/coco", "data"},
		task:        "person",
		epochs:      30,
		valFraction: 0.2,
		seed:        1,
		out:         "person.model",
		cfg:         train.Config{LearningRate: 0.05, BatchSize: 32, Flip: true, Workers: runtime.NumCPU()},
	}
}

func run(o options) error {
	if err := o.validate(); err != nil {
		return err
	}
	start := time.Now()
	var sources []source
	var trainSet, valSet []train.Example
	for _, root := range o.roots {
		src, err := loadSource(root, o.task, o.valFraction, o.seed, o.cfg.Workers)
		if err != nil {
			return err
		}
		if len(src.train)+len(src.val) == 0 {
			continue
		}
		no, yes := count(slices.Concat(src.train, src.val))
		fmt.Printf("%-10s %5d frames (%d yes, %d no): %d training, %d validation\n",
			root, len(src.train)+len(src.val), yes, no, len(src.train), len(src.val))
		sources = append(sources, src)
		trainSet = append(trainSet, src.train...)
		valSet = append(valSet, src.val...)
	}
	if len(trainSet) == 0 {
		return errors.New("no frames found; record some with collect or import COCO")
	}
	fmt.Printf("loaded in %v\n\n", time.Since(start).Round(time.Millisecond))

	net, err := model.Build()
	if err != nil {
		return err
	}
	nn.HeInit(net.Params(), rand.New(rand.NewPCG(o.seed, o.seed)))
	tr, err := train.New(net, o.cfg, o.seed)
	if err != nil {
		return err
	}
	best, err := tr.Fit(trainSet, valSet, o.epochs, func(r train.EpochReport) {
		mark := ""
		if r.Best {
			mark = "  best"
		}
		fmt.Printf("epoch %2d/%d  train loss %.3f  val loss %.3f  val acc %5.1f%%  %v%s\n",
			r.Epoch, o.epochs, r.TrainLoss, r.Val.Loss, 100*r.Val.Accuracy, r.Took.Round(100*time.Millisecond), mark)
	})
	if err != nil {
		return err
	}

	fmt.Printf("\nbest validation accuracy %.1f%%\n", 100*best.Accuracy)
	for _, src := range sources {
		score, err := tr.Evaluate(src.val)
		if err != nil {
			return err
		}
		fmt.Printf("  %-10s %5.1f%% of %d\n", src.root, 100*score.Accuracy, score.N)
	}
	if err := model.Save(o.out, net); err != nil {
		return err
	}
	fmt.Printf("saved %s\n", o.out)
	return nil
}
