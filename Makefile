.PHONY: build test test-coverage clean install lint vet check help

BINARY_NAME=cutCli

build:
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BINARY_NAME) .
	@echo "Build complete: ./$(BINARY_NAME)"

test:
	@echo "Running tests..."
	go test -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -cover ./...

clean:
	@echo "Cleaning..."
	rm -f $(BINARY_NAME)
	@echo "Clean complete"

install: build
	@echo "Installing $(BINARY_NAME)..."
	go install .
	@echo "Install complete"

lint:
	@echo "Installing golint if not present..."
	@if [ ! -f "$(GOLINT_PATH)" ]; then \
		echo "Installing golint..."; \
		go install golang.org/x/lint/golint@latest; \
	fi
	@echo "Running golint..."
	$(GOLINT_PATH) .
	@echo "Code quality checks passed!"

vet:
	@echo "Running govet..."
	go vet ./...

check: vet lint

help:
	@echo "Available targets:"
	@echo "  build              - Build the binary"
	@echo "  test               - Run tests"
	@echo "  test-coverage      - Run tests with coverage"
	@echo "  test-race          - Run tests with race detection"
	@echo "  lint               - Run code linting"
	@echo "  vet                - Run go vet"
	@echo "  check              - Run code style check"
	@echo "  clean              - Clean build artifacts"
	@echo "  install            - Install the binary"
	@echo "  help               - Show this help"
