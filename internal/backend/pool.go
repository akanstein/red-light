package backend

import (
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
)

// Pool holds a thread-safe set of backends that a strategy can draw from.
type Pool struct {
	mu        sync.RWMutex
	backends  []*Backend
	strategy  Strategy
	CurrentRR atomic.Int32
}

func NewPool(strategy Strategy, backends []*Backend) *Pool {
	pool := &Pool{
		mu:       sync.RWMutex{},
		backends: backends,
		strategy: strategy,
	}

	pool.CurrentRR.Store(0)

	return pool
}

func (p *Pool) Pick(r *http.Request) (*Backend, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	live := p.live()
	if len(live) == 0 {
		return nil, errors.New("no live backends available")
	}

	sel, ok := selectors[p.strategy]
	if !ok || sel == nil {
		return nil, fmt.Errorf("unknown strategy %d", p.strategy)
	}
	return sel(r, live, p)
}

// live returns the subset of backends currently marked alive, pre-sized to
// avoid repeated slice growth.
func (p *Pool) live() []*Backend {
	backends := p.backends
	live := make([]*Backend, 0, len(backends))
	for _, b := range backends {
		if b.IsAlive() {
			live = append(live, b)
		}
	}
	return live
}
