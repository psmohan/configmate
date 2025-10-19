.PHONY: all test build clean lint fmt vet install-tools

BINARY_NAME=configmate
GO=go
GOTEST=$(GO) test
GOVET=$(GO) vet
GOFMT=gofmt
GOLINT=golangci-lint

all: fmt vet lint test build

## test: Run all tests
test:
	$(GOTEST) -v -race -coverprofile=coverage.out -covermode=atomic ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

## build: Build the example binary
build:
	$(GO) build -o bin/$(BINARY_NAME) ./cmd/example

## clean: Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

## lint: Run linter
lint:
	$(GOLINT) run ./...

## fmt: Format all Go files
fmt:
	$(GOFMT) -s -w .

## vet: Run go vet
vet:
	$(GOVET) ./...

## install-tools: Install development tools
install-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

## help: Display this help message
help:
	@echo "Available targets:"
	@grep -E '^##' Makefile | sed 's/^## //'
