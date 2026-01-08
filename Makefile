.PHONY: build run test lint clean install-tools dev

build:
	@echo "🔨 Building..."
	go build -o bin/bot cmd/bot/main.go

run:
	@echo "🚀 Running bot..."
	go run cmd/bot/main.go

test:
	@echo "🧪 Running tests..."
	go test -v ./...

test-coverage:
	@echo "📊 Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

lint:
	@echo "🔍 Linting..."
	golangci-lint run

clean:
	@echo "🧹 Cleaning..."
	rm -rf bin/
	rm -f coverage.out

install-tools:
	@echo "📦 Installing dev tools..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/cosmtrek/air@latest

dev:
	@echo "🔄 Running in dev mode with hot reload..."
	air
