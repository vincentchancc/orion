SHELL := /bin/bash
GO ?= go

.PHONY: help build test build-scheduler test-gpuaware

help:
	@echo "Targets:"
	@echo "  make build            Run go build for all packages"
	@echo "  make test             Run go test for all packages"
	@echo "  make build-scheduler  Build scheduler binary into ./bin"
	@echo "  make test-gpuaware    Run gpuaware plugin unit tests"

build:
	$(GO) build ./...

test:
	$(GO) test ./...

build-scheduler:
	mkdir -p bin
	$(GO) build -o bin/orion-scheduler ./cmd/scheduler

test-gpuaware:
	$(GO) test ./internal/scheduler/gpuaware -v
