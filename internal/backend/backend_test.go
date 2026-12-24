package backend

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestServeHTTPProxiesToBackend(t *testing.T) {
	backendSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("hello from backend"))
	}))
	defer backendSrv.Close()

	b := newTestBackend(t, backendSrv.URL)

	req := httptest.NewRequest(http.MethodGet, "/foo", nil)
	rec := httptest.NewRecorder()
	b.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if body := rec.Body.String(); body != "hello from backend" {
		t.Errorf("body = %q, want %q", body, "hello from backend")
	}
}

func TestServeHTTPSetsForwardedFor(t *testing.T) {
	// The backend echoes the X-Forwarded-For header it receives; the test
	// then checks that the proxy forwarded the immediate client identity.
	backendSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.Header.Get("X-Forwarded-For")))
	}))
	defer backendSrv.Close()

	b := newTestBackend(t, backendSrv.URL)

	// httptest.NewRequest sets RemoteAddr to "192.0.2.1:1234".
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	b.ServeHTTP(rec, req)

	if body := rec.Body.String(); body != "192.0.2.1" {
		t.Errorf("backend saw X-Forwarded-For = %q, want %q", body, "192.0.2.1")
	}
}
