.PHONY: all build run test clean

BINARY_NAME=raus

all: build

build:
	@echo "Building..."
	@go build -o bin/$(BINARY_NAME) main.go

run:
	@go run main.go

install:
	@go install

test:
	@echo "Running tests..."
	@go test ./...

clean:
	@echo "Cleaning..."
	@rm -rf bin
	@go clean
