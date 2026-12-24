package backend

import (
	"net/http"
	"testing"
)

func newTestBackend(t *testing.T, rawURL string) *Backend {
	t.Helper()
	b, err := NewBackend(rawURL, 1)
	if err != nil {
		t.Fatalf("NewBackend(%q): %v", rawURL, err)
	}
	return b
}

func pickReq() (*http.Request, error) {
	return http.NewRequest(http.MethodGet, "http://example.com/", nil)
}

func TestPickNoLiveBackends(t *testing.T) {
	b := newTestBackend(t, "http://localhost:8081")
	b.SetAlive(false)

	pool := NewPool(RoundRobin, []*Backend{b})

	r, err := pickReq()
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if _, err := pool.Pick(r); err == nil {
		t.Fatal("Pick() error = nil, want error when no backends are live")
	}
}

func TestPickRoundRobinRotates(t *testing.T) {
	b1 := newTestBackend(t, "http://localhost:8081")
	b2 := newTestBackend(t, "http://localhost:8082")
	pool := NewPool(RoundRobin, []*Backend{b1, b2})

	want := []*Backend{b1, b2, b1, b2}
	for i, w := range want {
		r, err := pickReq()
		if err != nil {
			t.Fatalf("NewRequest: %v", err)
		}
		got, err := pool.Pick(r)
		if err != nil {
			t.Fatalf("Pick() error = %v", err)
		}
		if got != w {
			t.Errorf("Pick() #%d = backend at %p, want backend at %p", i+1, got, w)
		}
	}
}

func TestPickRoundRobinSkipsDeadBackend(t *testing.T) {
	b1 := newTestBackend(t, "http://localhost:8081")
	b2 := newTestBackend(t, "http://localhost:8082")
	b1.SetAlive(false)

	pool := NewPool(RoundRobin, []*Backend{b1, b2})

	r, err := pickReq()
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	got, err := pool.Pick(r)
	if err != nil {
		t.Fatalf("Pick() error = %v", err)
	}
	if got != b2 {
		t.Errorf("Pick() = backend at %p, want the live backend at %p", got, b2)
	}
}

func TestPickLeastConnection(t *testing.T) {
	b1 := newTestBackend(t, "http://localhost:8081")
	b2 := newTestBackend(t, "http://localhost:8082")
	b1.IncActiveConns()
	b1.IncActiveConns()

	pool := NewPool(LeastConnection, []*Backend{b1, b2})

	r, err := pickReq()
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	got, err := pool.Pick(r)
	if err != nil {
		t.Fatalf("Pick() error = %v", err)
	}
	if got != b2 {
		t.Errorf("Pick() = backend at %p, want the backend with fewer active connections at %p", got, b2)
	}
}

func TestPickLeastConnectionTieBreaksToFirst(t *testing.T) {
	b1 := newTestBackend(t, "http://localhost:8081")
	b2 := newTestBackend(t, "http://localhost:8082")

	pool := NewPool(LeastConnection, []*Backend{b1, b2})

	r, err := pickReq()
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	got, err := pool.Pick(r)
	if err != nil {
		t.Fatalf("Pick() error = %v", err)
	}
	if got != b1 {
		t.Errorf("Pick() = backend at %p, want the first backend at %p on a tie", got, b1)
	}
}

func TestPickUnknownStrategy(t *testing.T) {
	b := newTestBackend(t, "http://localhost:8081")
	pool := NewPool(Strategy(999), []*Backend{b})

	r, err := pickReq()
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if _, err := pool.Pick(r); err == nil {
		t.Fatal("Pick() error = nil, want error for unknown strategy")
	}
}
