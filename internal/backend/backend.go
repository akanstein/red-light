package backend

import (
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

type Backend struct {
	URL       *url.URL
	weight    int
	alive     atomic.Bool
	active    atomic.Int64
	fails     atomic.Int64
	proxy     *httputil.ReverseProxy
	transport *http.Transport
}

func NewBackend(rawURL string, weight int) (*Backend, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		log.Printf("Failed to parse backend URL %s: %v", rawURL, err)
		return nil, err
	}

	b := &Backend{
		URL:    parsedURL,
		weight: weight,
	}
	b.alive.Store(true)
	b.active.Store(0)
	b.fails.Store(0)
	b.transport = newTransport()
	b.proxy = &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(b.URL)

			// preserve client identity for backend
			if clientIP, _, err := net.SplitHostPort(r.In.RemoteAddr); err == nil {
				if prior, ok := r.In.Header["X-Forwarded-For"]; ok {
					clientIP = strings.Join(prior, ", ") + ", " + clientIP
				}
				r.Out.Header.Set("X-Forwarded-For", clientIP)
			}
			r.Out.Header.Set("X-Forwarded-Proto", schemeOf(r.In))
		},
		Transport: b.transport,
		ErrorHandler: func(rw http.ResponseWriter, req *http.Request, err error) {
			log.Printf("Backend %s failed: %v", b.URL.Host, err)
			rw.WriteHeader(http.StatusBadGateway)
		},
	}

	return b, nil
}

// IsAlive reports whether the backend is currently marked alive.
func (b *Backend) IsAlive() bool {
	return b.alive.Load()
}

// SetAlive changes the alive state of the backend.
func (b *Backend) SetAlive(v bool) {
	b.alive.Store(v)
}

// ActiveConns returns the number of active connections being served by the backend.
func (b *Backend) ActiveConns() int64 {
	return b.active.Load()
}

// IncActiveConns increments the number of active connections by one.
func (b *Backend) IncActiveConns() {
	b.active.Add(1)
}

// DecActiveConns decrements the number of active connections by one.
func (b *Backend) DecActiveConns() {
	b.active.Add(-1)
}

// ServeHTTP proxies the request to this backend using the backend's own
// reverse proxy.
func (b *Backend) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.proxy.ServeHTTP(w, r)
}

func newTransport() *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second, // Set the timeout for establishing a connection
			KeepAlive: 30 * time.Second,
		}).DialContext,

		// Key parameters for connection pooling and reuse
		MaxIdleConns:          100,              // Maximum number of idle connections across all hosts
		MaxIdleConnsPerHost:   10,               // Maximum number of idle connections per host
		MaxConnsPerHost:       0,                // 0 = no limit, can be adjusted based on expected load
		IdleConnTimeout:       90 * time.Second, // Timeout for idle connections
		TLSHandshakeTimeout:   10 * time.Second, // Timeout for TLS handshake
		ExpectContinueTimeout: 1 * time.Second,  // Timeout for Expect: 100-continue responses

		ResponseHeaderTimeout: 10 * time.Second, // Timeout for reading response headers
		DisableCompression:    false,
		ForceAttemptHTTP2:     true, // Enable HTTP/2 support if the server supports it
	}
}

func schemeOf(r *http.Request) string {
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		return "https"
	}
	return "http"
}
