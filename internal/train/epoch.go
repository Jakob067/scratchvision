package train

import "deskwatch/internal/dataset"

// Epoch trains once on every example, in mini-batches. The order is shuffled
// each time: in a fixed order the network would learn the order along with
// the task. With Config.Flip, each example is mirrored at random. It returns
// the mean training loss.
func (t *Trainer) Epoch(examples []Example) (float64, error) {
	order := t.rng.Perm(len(examples))
	batch := make([]Example, 0, t.cfg.BatchSize)
	total := 0.0
	for start := 0; start < len(order); start += t.cfg.BatchSize {
		batch = batch[:0]
		for _, i := range order[start:min(start+t.cfg.BatchSize, len(order))] {
			ex := examples[i]
			if t.cfg.Flip && t.rng.IntN(2) == 0 {
				ex.X = dataset.Flip(ex.X)
			}
			batch = append(batch, ex)
		}
		loss, err := t.batch(batch)
		if err != nil {
			return 0, err
		}
		total += loss * float64(len(batch))
	}
	if len(examples) == 0 {
		return 0, nil
	}
	return total / float64(len(examples)), nil
}
