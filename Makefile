.PHONY: help deps fmt vet build test demo check

help:
	@echo "deps   - install pinned TypeScript bridge dependency"
	@echo "fmt    - format Go sources"
	@echo "vet    - run go vet"
	@echo "build  - build all Go packages"
	@echo "test   - run all tests"
	@echo "demo   - build and run the utilities example"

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
