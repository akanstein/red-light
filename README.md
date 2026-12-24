# red-light

A small HTTP load balancer / reverse proxy written in Go. It listens on a
single address, distributes incoming requests across a pool of backends
using a pluggable balancing strategy, and forwards each request through the
chosen backend's own reverse proxy.

## Features

- **Balancing strategies** — `roundrobin` and `least-connection`, selected
  per run. Backends can also be marked alive/dead, and only live backends
  receive traffic.
- **Layered configuration** — built-in defaults, a JSON config file,
  environment variables, and CLI flags, each overriding the previous layer.
- **Connection-aware proxying** — per-backend `http.Transport` with
  connection pooling, timeouts, and HTTP/2 support; client identity is
  preserved via `X-Forwarded-For` / `X-Forwarded-Proto`.
- **Weighted backends** — weights are parsed and validated per backend
  (weighted round-robin is not yet implemented; see below).

## Quick start

```sh
make build          # compiles to bin/red-light
./bin/red-light -backends http://localhost:8081,http://localhost:8082
```

Or run the end-to-end demo, which starts dummy backends from
`internal/config/example_config.json`, sends a burst of requests through
the balancer, and prints the traffic distribution:

```sh
make demo           # 10 requests per run
make demo REQS=50
```

## Configuration

Settings are resolved in this order (later layers win):

1. **Defaults** — listen on `:8000`, strategy `roundrobin`, one backend at
   `http://localhost:8080`.
2. **JSON config file** — `-config path/to/config.json`. Omitted fields
   keep their defaults. See `internal/config/example_config.json`:

   ```json
   {
     "listen_addr": ":8000",
     "strategy": "least-connection",
     "backends": [
       { "url": "http://localhost:8081", "weight": 1 },
       { "url": "http://localhost:8082", "weight": 2 }
     ]
   }
   ```

3. **Environment variables** — `LISTEN_ADDR`, `STRATEGY`, and `BACKENDS`
   (comma-separated `url` or `url|weight` entries, e.g.
   `BACKENDS=http://a:8081|2,http://b:8082`).

4. **CLI flags** — `-config`, `-addr`, `-strategy`, and `-backends`
   (repeatable).

### Strategies

| Value              | Behavior                                                                                        |
| ------------------ | ----------------------------------------------------------------------------------------------- |
| `roundrobin`       | Requests rotate across live backends.                                                           |
| `least-connection` | Requests go to the backend with the fewest active connections; ties break to the first backend. |

`weighted-rr` and `ip-hash` are declared in the strategy enum but not yet
implemented; selecting them fails explicitly rather than silently falling
back to another strategy.

## Development

```sh
make test   # runs the test suite with the race detector
make fmt    # gofmt -w .
```

## Project layout

```
cmd/red-light/        main package: flag parsing, wiring, proxy handler
internal/backend/     Backend (per-backend reverse proxy), Pool, strategies
internal/config/      config loading, env/flag overlays, validation
scripts/demo.sh       end-to-end smoke test with dummy backends
```
