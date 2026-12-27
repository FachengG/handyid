GO ?= go
FUZZTIME ?= 10s

.PHONY: test race lint fuzz bench dist test-bindings test-artifacts clean

test:
	$(GO) test ./...

race:
	$(GO) test -race -cover ./...

lint:
	golangci-lint run ./...

fuzz:
	$(GO) test -run '^$$' -fuzz=FuzzEncodeDecodeRoundTrip -fuzztime=$(FUZZTIME) ./tests
	$(GO) test -run '^$$' -fuzz=FuzzDecodeSlot -fuzztime=$(FUZZTIME) ./tests

bench:
	$(GO) test -run '^$$' -bench=. -benchmem ./tests

# Build all precompiled artifacts into dist/ (CLI, WASM, C shared library, Java jar).
dist:
	./scripts/build-dist.sh

# Run available cross-language parity tests against dist/.
test-bindings:
	./scripts/test-bindings.sh

test-artifacts:
	./scripts/test-artifacts.sh

clean:
	rm -rf dist
