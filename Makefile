# Project variables
BINARY_NAME=groupie-tracker
MAIN_PATH=./cmd/web

.PHONY: all build run test test-v coverage fmt clean help

## all: Default target - runs tests then builds binary
all: test build

## build: Compiles the Go web application into a binary in root
build:
	@echo "[BUILD] Compiling binary..."
	go build -o $(BINARY_NAME) $(MAIN_PATH)
	@echo "[BUILD] Success! Binary built: ./$(BINARY_NAME)"

## run: Runs the web application directly
run:
	@echo "[RUN] Starting application..."
	go run $(MAIN_PATH)

## test: Runs all project unit tests quietly
test:
	@echo "[TEST] Running unit tests..."
	go test ./...

## test-v: Runs all unit tests with detailed verbose output
test-v:
	@echo "[TEST] Running verbose tests..."
	go test -v ./...

## coverage: Runs tests and outputs package code coverage
coverage:
	@echo "[COVERAGE] Calculating test coverage..."
	go test -cover ./...

## fmt: Automatically formats all Go code files using gofmt
fmt:
	@echo "[FMT] Formatting Go files..."
	go fmt ./...

## clean: Removes compiled binaries and temporary test artifacts
clean:
	@echo "[CLEAN] Cleaning project files..."
	rm -f $(BINARY_NAME)
	rm -f coverage.out
	@echo "[CLEAN] Done."

## help: Displays available Makefile commands
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST)