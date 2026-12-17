package train

import (
	"errors"
	"sync"

	"deskwatch/internal/nn"
)

// pool holds one replica of the network per worker. Replicas share the
// weights but keep their own gradients and inputs, so they can work on
// different examples at the same time. The weights change only in Step,
// after every worker has finished.
type pool struct {
	net      *nn.Network
	replicas []*nn.Network
}

func newPool(net *nn.Network, workers int) *pool {
	p := &pool{net: net}
	for range workers {
		p.replicas = append(p.replicas, net.Replica())
	}
	return p
}

// result is what one or more examples produced.
type result struct {
	loss  float64
	right int
}

// run calls fn for every example, spread over the workers: worker w takes
// examples w, w+k, w+2k, … Each worker adds up its own results, and the
// totals are combined at the end in a fixed order, so a run with the same
// number of workers gives exactly the same numbers every time.
func (p *pool) run(examples []Example, fn func(*nn.Network, Example) (result, error)) (result, error) {
	k := min(len(p.replicas), len(examples))
	parts := make([]result, k)
	errs := make([]error, k)
	var wg sync.WaitGroup
	for w := range k {
		wg.Go(func() {
			for i := w; i < len(examples); i += k {
				r, err := fn(p.replicas[w], examples[i])
				if err != nil {
					errs[w] = err
					return
				}
				parts[w].loss += r.loss
				parts[w].right += r.right
			}
		})
	}
	wg.Wait()
	var total result
	for _, r := range parts {
		total.loss += r.loss
		total.right += r.right
	}
	return total, errors.Join(errs...)
}

// gather adds the gradients of all replicas to the network's own and clears
// the replicas' for the next batch.
func (p *pool) gather() {
	params := p.net.Params()
	for _, r := range p.replicas {
		for i, rp := range r.Params() {
			for j, g := range rp.Grad.Data {
				params[i].Grad.Data[j] += g
			}
			rp.Grad.Zero()
		}
	}
}
