package train

import (
	"time"

	"deskwatch/internal/nn"
)

// EpochReport describes one finished epoch.
type EpochReport struct {
	Epoch     int // counted from 1
	TrainLoss float64
	Val       Score
	Took      time.Duration
	Best      bool // best validation accuracy so far
}

// Fit trains for the given number of epochs and measures the validation set
// after each one. Once a network starts memorising its training examples,
// training loss keeps falling while validation gets worse; so at the end
// the network gets back the weights of the epoch with the best validation
// accuracy, and Fit returns that epoch's score. report, if not nil, is
// called after every epoch.
func (t *Trainer) Fit(train, val []Example, epochs int, report func(EpochReport)) (Score, error) {
	params := t.net.Params()
	best, bestWeights := Score{Accuracy: -1}, snapshot(params)
	for e := 1; e <= epochs; e++ {
		start := time.Now()
		loss, err := t.Epoch(train)
		if err != nil {
			return Score{}, err
		}
		score, err := t.Evaluate(val)
		if err != nil {
			return Score{}, err
		}
		isBest := score.Accuracy > best.Accuracy
		if isBest {
			best, bestWeights = score, snapshot(params)
		}
		if report != nil {
			report(EpochReport{Epoch: e, TrainLoss: loss, Val: score, Took: time.Since(start), Best: isBest})
		}
	}
	restore(params, bestWeights)
	if best.Accuracy < 0 { // no epochs
		return t.Evaluate(val)
	}
	return best, nil
}

// snapshot copies the current weights.
func snapshot(params []nn.Param) [][]float64 {
	s := make([][]float64, len(params))
	for i, p := range params {
		s[i] = append([]float64(nil), p.Value.Data...)
	}
	return s
}

// restore copies weights back in place, so replicas sharing them see the
// change too.
func restore(params []nn.Param, s [][]float64) {
	for i, p := range params {
		copy(p.Value.Data, s[i])
	}
}
