# AIBook Quick Start Guide

## What is AIBook?

A WhatsApp/Telegram/Discord bot that sends you a book chunk by chunk and answers your questions about what you've read using AI - no spoilers!

## Setup (5 minutes)

### 1. Prerequisites

```bash
# Check Go version
go version  # Need 1.21+

# Check Ollama
ollama --version
ollama list  # Should show llama3.2:3b
```

### 2. Clone and Install

```bash
git clone git@github.com:kuma-ninja/aibook.git
cd aibook
go mod download
```

### 3. Configure

```bash
# Copy example env
cp .env.example .env

# Edit .env and add your Discord bot token
nano .env
```

> For WhatsApp setup, see the [WhatsApp Setup section in README.md](README.md#️-whatsapp-setup-manual-setup-required).

### 4. Create a Bot (Discord)

1. Go to https://discord.com/developers/applications
2. New Application → "AIBook"
3. Bot → Add Bot → Copy Token
4. Enable MESSAGE CONTENT INTENT
5. OAuth2 → URL Generator → bot + applications.commands
6. Bot Permissions: Send Messages, Read Messages, Read Message History
7. Invite bot to your server using generated URL

> For WhatsApp or Telegram setup, see [README.md](README.md#-deployment).

### 5. Start Ollama

```bash
# In separate terminal
ollama serve

# Pull model if needed
ollama pull llama3.2:3b
```

### 6. Run Bot

```bash
go run cmd/bot/main.go
```

## Usage

### Load a Book

```bash
# 1. Put PDF in books/ folder
cp ~/my-book.pdf books/

# 2. In Discord
!load my-book.pdf "My Book Title"
!books  # See loaded books
```

### Start Reading

```
!start <book-id>   # Copy ID from !books
!next              # Get next chunk
!next              # And another...
```

### Ask Questions

```
Who is the main character?
What happened in the last paragraph?
Summarize what I've read so far
```

### Check Progress

```
!status   # See progress
!pause    # Take a break
```

## Troubleshooting

### "Ollama not available"

```bash
# Make sure Ollama is running
ollama serve

# Test it
curl http://localhost:11434/api/tags
```

### "PDF file not found"

```bash
# Check file exists
ls -la books/

# File name must match exactly
!load alice.pdf "Alice"  # Not Alice.pdf or alice.PDF
```

### "Failed to parse PDF"

- PDF might be scanned images (no text)
- Try a different PDF with actual text

## Commands Reference

```
!help              - Show help
!books             - List books
!load <file> <title> - Load PDF
!start <book-id>   - Start reading
!next              - Next chunk
!status            - Show progress
!pause             - Pause
```

## What's Working

✅ Load PDFs  
✅ Track reading progress  
✅ Answer questions with AI  
✅ Anti-spoiler protection  
✅ Multiple users  
✅ Multiple books

## What's Coming

🚧 Auto-send chunks  
🚧 Adjust reading speed  
🚧 Jump to chapters  
🚧 Pretty Discord embeds

## Need Help?

Check PROJECT_CONTEXT.md for detailed technical information.
