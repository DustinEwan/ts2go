.PHONY: help deps fmt vet build test demo check coverage coverage-check coverage-parity explain sourcemap conformance bench bench-parity bench-report generate check-generated

help:
	@echo "deps   - install pinned TypeScript bridge dependency"
	@echo "fmt    - format Go sources"
	@echo "vet    - run go vet"
	@echo "build  - build all Go packages"
	@echo "test   - run all tests"
	@echo "demo   - build and run the utilities example"
	@echo "coverage - report examples and corpus coverage as JSON"
	@echo "coverage-check - fail on coverage drift from the checked-in baseline"
	@echo "coverage-parity - compare corpus fixtures that have a Node oracle"
	@echo "explain - print updated TSG3002/TSG4001 diagnostics"
	@echo "sourcemap - build an example with a JSON source map"
	@echo "conformance - run the full test suite"
	@echo "bench-parity - compare Node jiti runs with generated Go binaries"
	@echo "bench - run cold and warm benchmarks once"
	@echo "bench-report - run benchmarks 5 times and write bench/RESULTS.md"
	@echo "generate - regenerate derived artifacts (runtime catalog, support matrix)"
	@echo "check-generated - fail if derived artifacts are stale"

deps:
	cd tools/tsapi && npm install --offline --no-audit --no-fund

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './tools/tsapi/node_modules/*')

vet:
	go vet ./...

build:
	go build ./...

test:
	go test ./... -count=1

demo:
	go run ./cmd/ts2go build ./examples/utilities -o ./build/utilities -m example.com/ts2go/utilities
	./build/utilities/app

check:
	go run ./cmd/ts2go check ./examples/utilities

coverage:
	go run ./cmd/ts2go coverage ./examples ./testdata/corpus --json

coverage-check:
	go run ./cmd/ts2go coverage ./examples ./testdata/corpus --baseline testdata/coverage/baseline.json

coverage-parity:
	go run ./cmd/ts2go coverage ./testdata/corpus --parity --csv

explain:
	@go run ./cmd/ts2go explain TSG3002
	@go run ./cmd/ts2go explain TSG4001

sourcemap:
	go run ./cmd/ts2go build ./examples/try_catch -o ./build/try_catch -m example.com/ts2go/trycatch --sourcemap

conformance:
	go test ./... -count=1

bench-parity:
	go test ./bench -run TestParity -count=1 -v

bench:
	go test ./bench -run TestParity -bench . -benchmem -count=1

bench-report:
	go test ./bench -run TestParity -bench . -benchmem -count=5

generate:
	go run ./tools/builtins-gen

check-generated:
	go run ./tools/builtins-gen
	git diff --exit-code -- runtime/tsgo/catalog.go runtime/tsgo/dispatch.go docs/support-matrix.md
