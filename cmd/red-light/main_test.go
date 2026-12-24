package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akanstein/red-light/internal/backend"
)

func TestGetProxyProxiesToPickedBackend(t *testing.T) {
	backendSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("hello from backend"))
	}))
	defer backendSrv.Close()

	b, err := backend.NewBackend(backendSrv.URL, 1)
	if err != nil {
		t.Fatalf("NewBackend: %v", err)
	}

	pool := backend.NewPool(backend.RoundRobin, []*backend.Backend{b})
	handler := getProxy(pool)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if body := rec.Body.String(); body != "hello from backend" {
		t.Errorf("body = %q, want %q", body, "hello from backend")
	}
	if n := b.ActiveConns(); n != 0 {
		t.Errorf("ActiveConns = %d, want 0 after request completes", n)
	}
}

func TestGetProxyReturns503WhenNoLiveBackends(t *testing.T) {
	b, err := backend.NewBackend("http://localhost:1", 1)
	if err != nil {
		t.Fatalf("NewBackend: %v", err)
	}
	b.SetAlive(false)

	pool := backend.NewPool(backend.RoundRobin, []*backend.Backend{b})
	handler := getProxy(pool)

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusServiceUnavailable)
	}
}

func TestBackendListFlag(t *testing.T) {
	var b backendList
	if err := b.Set("http://a:8081"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if err := b.Set("http://b:8082"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	want := "http://a:8081,http://b:8082"
	if got := b.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
