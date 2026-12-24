#!/usr/bin/env bash
#
# demo.sh — end-to-end smoke test for the red-light load balancer.
#
# Starts one dummy backend per address listed in
# internal/config/example_config.json, runs the load balancer against that
# config, sends a burst of requests through it, and prints how the traffic
# was distributed between the backends.
#
# Two runs are shown:
#   1. the config file as-is (least-connection). Requests are sent
#      sequentially and ties break to the first backend, so this usually
#      sends everything to one backend — expected, not a bug.
#   2. the same traffic with -strategy roundrobin, which also demonstrates
#      that CLI flags override the config file.
#
# Usage: scripts/demo.sh [REQUEST_COUNT]   (default: 10)

set -euo pipefail

cd "$(dirname "$0")/.."

CONFIG="internal/config/example_config.json"
REQS="${1:-10}"
WORKDIR="$(mktemp -d)"
BIN="$WORKDIR/red-light-lb"
LB_PID=""
BACKEND_PIDS=""

command -v python3 >/dev/null 2>&1 || { echo "python3 is required" >&2; exit 1; }
command -v curl >/dev/null 2>&1 || { echo "curl is required" >&2; exit 1; }

LISTEN_ADDR=$(python3 -c '
import json, sys
print(json.load(open(sys.argv[1]))["listen_addr"])
' "$CONFIG")

BACKEND_URLS=$(python3 -c '
import json, sys
cfg = json.load(open(sys.argv[1]))
print(" ".join(b["url"] for b in cfg["backends"]))
' "$CONFIG")

LB_URL="http://localhost${LISTEN_ADDR}"

cleanup() {
    if [ -n "$LB_PID" ]; then
        kill "$LB_PID" 2>/dev/null || true
    fi
    for pid in $BACKEND_PIDS; do
        kill "$pid" 2>/dev/null || true
    done
    rm -rf "$WORKDIR"
}
trap cleanup EXIT INT TERM

# One dummy backend per URL; each answers with its own host:port so we can
# see which one the load balancer routed each request to.
HOSTPORTS=""
for url in $BACKEND_URLS; do
    hp=${url#*://} # strip scheme
    hp=${hp%%/*}   # strip any path
    HOSTPORTS="$HOSTPORTS $hp"
done

for hp in $HOSTPORTS; do
    python3 -c '
import sys
from http.server import BaseHTTPRequestHandler, HTTPServer

port = int(sys.argv[1].split(":")[1])

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        body = b"backend " + sys.argv[1].encode() + b"\n"
        self.send_response(200)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def log_message(self, *args):
        pass

HTTPServer(("127.0.0.1", port), Handler).serve_forever()
' "$hp" >/dev/null 2>&1 &
    BACKEND_PIDS="$BACKEND_PIDS $!"
done

# Wait until every backend accepts connections.
for hp in $HOSTPORTS; do
    for _ in $(seq 1 25); do
        if curl -s -o /dev/null "http://$hp/"; then
            break
        fi
        sleep 0.2
    done
done

echo "building load balancer..."
go build -o "$BIN" ./cmd/red-light

# run_traffic LABEL [extra LB flags...] — start the LB, wait for it, send
# REQS requests, and print the per-backend distribution.
run_traffic() {
    local label=$1
    shift
    "$BIN" -config "$CONFIG" "$@" >/dev/null 2>&1 &
    LB_PID=$!

    for _ in $(seq 1 25); do
        if curl -s -o /dev/null "$LB_URL/"; then
            break
        fi
        sleep 0.2
    done

    echo "== $label =="
    for _ in $(seq 1 "$REQS"); do
        curl -s "$LB_URL/"
    done | sort | uniq -c | sed 's/^/  /'

    kill "$LB_PID" 2>/dev/null || true
    wait "$LB_PID" 2>/dev/null || true
    LB_PID=""
}

run_traffic "strategy from config file (least-connection)"
echo
run_traffic "flag override: -strategy roundrobin" -strategy roundrobin

echo
echo "done — backends and load balancer stopped."