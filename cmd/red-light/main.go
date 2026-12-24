package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/akanstein/red-light/internal/backend"
	"github.com/akanstein/red-light/internal/config"
)

type backendList []string

func (b *backendList) String() string {
	return strings.Join(*b, ",")
}

func (b *backendList) Set(v string) error {
	*b = append(*b, v)
	return nil
}

func main() {
	fs := flag.NewFlagSet("red-light", flag.ContinueOnError)
	var backends backendList
	fs.String("config", "", "path to json config file")
	fs.String("addr", "", "listen address")
	fs.String("strategy", "", "strategy: roundrobin|least-connection")
	fs.Var(&backends, "backends", "backend url[|weight]; repeatable")
	if err := fs.Parse(os.Args[1:]); err != nil {
		log.Fatal(err)
	}

	cfg := config.Default()
	if p := fs.Lookup("config").Value.String(); p != "" {
		loaded, err := config.LoadJson(p)
		if err != nil {
			log.Fatalf("config: %v", err)
		}
		cfg = loaded
	}

	if err := config.ApplyEnvConfig(&cfg); err != nil {
		log.Fatalf("env config: %v", err)
	}
	if err := config.ApplyFlags(&cfg, fs); err != nil {
		log.Fatalf("flags: %v", err)
	}

	if err := cfg.Validate(); err != nil {
		log.Fatal(err)
	}
	st, err := backend.ParseStrategy(cfg.Strategy)
	if err != nil {
		log.Fatal(err)
	}

	backend_list := make([]*backend.Backend, 0, len(cfg.Backends))
	for _, b := range cfg.Backends {
		bc, err := backend.NewBackend(b.URL, b.Weight)
		if err != nil {
			log.Fatalf("backend %s: %v", b.URL, err)
		}
		backend_list = append(backend_list, bc)
	}

	pool := backend.NewPool(st, backend_list)

	server := &http.Server{Addr: cfg.ListenAddr, Handler: getProxy(pool), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}

// getProxy returns an http.Handler that, for each incoming request, picks a
// live backend from the pool and proxies the request to it using that
// backend's own reverse proxy.
func getProxy(pool *backend.Pool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := pool.Pick(r)
		if err != nil {
			http.Error(w, "no live backend available", http.StatusServiceUnavailable)
			return
		}

		b.IncActiveConns()
		defer b.DecActiveConns()

		b.ServeHTTP(w, r)
	})
}
