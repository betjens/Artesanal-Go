.PHONY: help fmt vet test test-race coverage bench check

help:
	@echo "fmt          Format Go source files"
	@echo "vet          Run go vet"
	@echo "test         Run tests"
	@echo "test-race    Run tests with the race detector"
	@echo "coverage     Run tests with coverage"
	@echo "bench        Run benchmarks"
	@echo "check        Run formatting, vet, and tests"

fmt:
	go fmt ./...

vet:
	go vet ./...

test:
	go test ./...

test-race:
	go test -race ./...

coverage:
	go test -cover ./...

bench:
	go test -bench=. ./...

check: fmt vet test