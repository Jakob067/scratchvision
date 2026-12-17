package train

import (
	"math/rand/v2"
	"testing"
)

func TestFitKeepsBestEpoch(t *testing.T) {
	rng := rand.New(rand.NewPCG(6, 6))
	train, val := brightDark(rng, 100), brightDark(rng, 50)
	// A learning rate this high makes later epochs jump around, so the best
	// epoch is often not the last one.
	tr := newTrainer(t, tinyNet(t), Config{LearningRate: 2, BatchSize: 4, Workers: 2})
	var reports []EpochReport
	best, err := tr.Fit(train, val, 8, func(r EpochReport) { reports = append(reports, r) })
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 8 || reports[0].Epoch != 1 || !reports[0].Best {
		t.Fatalf("reports %+v", reports)
	}
	top := 0.0
	for _, r := range reports {
		top = max(top, r.Val.Accuracy)
	}
	if best.Accuracy != top {
		t.Errorf("best %.3f, but an epoch reached %.3f", best.Accuracy, top)
	}
	now, err := tr.Evaluate(val)
	if err != nil {
		t.Fatal(err)
	}
	if now != best {
		t.Errorf("network scores %+v after Fit, want the best epoch's %+v", now, best)
	}
}
