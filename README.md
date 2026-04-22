# 📚 AIBook

A WhatsApp/Telegram/Discord bot that progressively sends book content and answers questions using local AI (Ollama).

## Features

- 📖 Send book content progressively (chunk by chunk)
- 🤖 Answer questions about what has been read (no spoilers!)
- 🔌 Platform-agnostic (Telegram, Discord, WhatsApp support)
- 🏠 Runs locally with Ollama (no API costs)
- 🧪 Built with TDD

## Prerequisites

- Go 1.21+
- Ollama with Llama 3.2 model
- PostgreSQL 16+

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and configure
3. Install dependencies: `go mod download`
4. Run: `make run`

## Development

- `make build` - Build the binary
- `make run` - Run the bot
- `make test` - Run tests
- `make test-coverage` - Run tests with coverage report
- `make lint` - Lint the code
- `make dev` - Run with hot reload (requires air)

## Architecture

Built with clean architecture principles, using the adapter pattern for platform independence.
