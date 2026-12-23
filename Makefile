.PHONY: help fmt fmt-check vet test test-race coverage bench check

help:
	@echo "fmt          Format Go source files"
	@echo "fmt-check    Verify Go source files are formatted"
	@echo "vet          Run go vet"
	@echo "test         Run tests"
	@echo "test-race    Run tests with the race detector"
	@echo "coverage     Run tests with coverage"
	@echo "bench        Run benchmarks"
	@echo "check        Run formatting check, vet, and tests"

fmt:
	go fmt ./...

fmt-check:
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "The following files are not formatted with gofmt:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

vet:
	go vet ./...

test:
	go test ./...

test-race:
	CGO_ENABLED=1 go test -race ./...

coverage:
	go test -cover ./...

bench:
	go test -run='^$$' -bench=. -benchmem ./05-testing-quality/quality-workflow ./06-performance/...

check: fmt-check vet test