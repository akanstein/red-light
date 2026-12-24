package backend

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

type Strategy int

const (
	RoundRobin      Strategy = 1
	WeightedRR      Strategy = 2
	LeastConnection Strategy = 3
	IPHash          Strategy = 4
)

// selector chooses which backend should serve a request, given the set of
// live backends. Strategies that need request context (e.g. IP hashing) or
// internal state (e.g. round-robin rotation) can rely on it.
type selector func(r *http.Request, backends []*Backend, pool *Pool) (*Backend, error)

// selectors maps each strategy to its selection function. Declared-but-
// unimplemented strategies are deliberately absent from this map, so an
// unimplemented strategy produces an explicit error at pick time instead of
// silently falling back to some other balancing behavior.
var selectors = map[Strategy]selector{
	LeastConnection: leastConnection,
	RoundRobin:      roundRobin,
}

func ParseStrategy(s string) (Strategy, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "roundrobin", "round-robin":
		return RoundRobin, nil
	case "leastconnection", "least-connection":
		return LeastConnection, nil
	default:
		return 0, fmt.Errorf("unknown strategy %q", s)
	}
}

// leastConnection picks the backend currently serving the fewest active
// connections.
//
// Each backend's count is read once via an atomic load, so the snapshot can
// go stale under concurrent load; that is an acceptable approximation for
// balancing decisions. Ties are broken by iteration order (strict "<"),
// which keeps selection deterministic.
func leastConnection(_ *http.Request, backends []*Backend, _ *Pool) (*Backend, error) {
	if len(backends) == 0 {
		return nil, errors.New("no live backends available")
	}

	var (
		best    *Backend
		minConn = int64(0)
	)
	for _, b := range backends {
		n := b.ActiveConns()
		if best == nil || n < minConn {
			best, minConn = b, n
		}
	}
	return best, nil
}

func roundRobin(_ *http.Request, backends []*Backend, pool *Pool) (*Backend, error) {
	if len(backends) == 0 {
		return nil, errors.New("no live backends available")
	}

	idx := int(pool.CurrentRR.Add(1)-1) % len(backends)
	return backends[idx], nil
}
