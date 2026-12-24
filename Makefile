# red-light

# Output binary and the package that produces it.
BIN  := bin/red-light
PKG  := ./cmd/red-light

# Number of requests each demo run sends through the load balancer.
REQS ?= 10

.PHONY: build test fmt demo

# build compiles the load balancer into $(BIN).
build:
	@mkdir -p $(dir $(BIN))
	go build -o $(BIN) $(PKG)

# test runs the test suite with the race detector.
test:
	go test -race -count=1 ./...

# fmt formats all Go sources in place.
fmt:
	gofmt -w .

# demo spins up the example backends from internal/config/example_config.json,
# runs the load balancer against them, and prints the traffic distribution.
# Usage: make demo [REQS=20]
demo:
	./scripts/demo.sh $(REQS)
