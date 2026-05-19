package core

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
)

// allowedUploadHosts is the CDN domain allowlist for file downloads (SEC-02, D-01).
// Only URLs from these hosts are accepted to prevent SSRF.
var allowedUploadHosts = map[string]bool{
	"cdn.discordapp.com": true,
	"api.telegram.org":   true,
}

// markdownEscaper replaces markdown special characters with backslash-escaped versions (SEC-03, D-05).
var markdownEscaper = strings.NewReplacer(
	"*", "\\*",
	"_", "\\_",
	"`", "\\`",
	"~", "\\~",
	"|", "\\|",
	">", "\\>",
)

// sanitizeTitle cleans a user-provided book title (SEC-03).
// Strips control characters, truncates to maxLen runes, and escapes markdown.
func sanitizeTitle(title string, maxLen int) string {
	// Strip control characters, preserve unicode and emoji (D-05)
	title = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, title)

	// Truncate to max length in runes (D-04)
	runes := []rune(title)
	if len(runes) > maxLen {
		title = string(runes[:maxLen])
	}

	// Escape markdown special characters (D-05)
	title = markdownEscaper.Replace(title)

	return strings.TrimSpace(title)
}

// handleFileUpload processes an uploaded PDF file
func (b *BotOrchestrator) handleFileUpload(ctx context.Context, user *repository.User, msg adapters.IncomingMessage) {
	fu := msg.FileUpload
	log.Printf("Received PDF upload from %s: %s (%d bytes)", user.Username, fu.Filename, fu.Size)

	// Handle local file paths (WhatsApp adapter writes media to temp files per D-04)
	if strings.HasPrefix(fu.URL, string(os.PathSeparator)) {
		log.Printf("Processing local file upload: %s", fu.Filename)

		b.sendMessage(ctx, msg.ChatID, fmt.Sprintf("Processing %s, please wait...", fu.Filename))
		_ = b.messagingClient.SendTyping(ctx, msg.ChatID)

		file, err := os.Open(fu.URL)
		if err != nil {
			log.Printf("Failed to open local file %s: %v", fu.URL, err)
			b.sendError(ctx, msg.ChatID, "Failed to open uploaded file. Please try again.")
			return
		}
		defer func() { _ = file.Close() }()

		title := strings.TrimSuffix(fu.Filename, ".pdf")
		title = strings.TrimSuffix(title, ".PDF")
		title = sanitizeTitle(title, 200)

		book, err := b.bookManager.LoadBookFromReader(ctx, file, fu.Filename, title, "Unknown Author", 500)
		if err != nil {
			log.Printf("Failed to process uploaded book: %v", err)
			b.sendError(ctx, msg.ChatID, fmt.Sprintf("Failed to process the PDF: %v", err))
			return
		}

		b.sendMessage(ctx, msg.ChatID, fmt.Sprintf(
			"Book uploaded successfully!\n\nTitle: %s\nChunks: %d\nID: `%s`\n\nUse `!start %s` to start reading.",
			book.Title, book.TotalChunks, book.ID, book.ID,
		))
		return
	}

	// Validate URL domain against CDN allowlist (SEC-02, D-01)
	parsedURL, err := url.Parse(fu.URL)
	if err != nil {
		b.sendError(ctx, msg.ChatID, "Invalid file URL.")
		return
	}
	if !allowedUploadHosts[parsedURL.Hostname()] {
		log.Printf("⚠️ Blocked file download from disallowed host: %s", parsedURL.Hostname())
		b.sendError(ctx, msg.ChatID, "File download blocked: URL domain is not allowed.")
		return
	}

	b.sendMessage(ctx, msg.ChatID, fmt.Sprintf("Processing %s, please wait...", fu.Filename))
	_ = b.messagingClient.SendTyping(ctx, msg.ChatID)

	// Download with timeout (SEC-02, D-03)
	downloadCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(downloadCtx, "GET", fu.URL, nil)
	if err != nil {
		b.sendError(ctx, msg.ChatID, "Failed to download the file. Please try again.")
		return
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		b.sendError(ctx, msg.ChatID, "Failed to download the file. Please try again.")
		return
	}
	defer func() { _ = resp.Body.Close() }()

	// Check ContentLength if known (SEC-02, D-02)
	if resp.ContentLength > 0 && resp.ContentLength > MaxFileSize {
		b.sendError(ctx, msg.ChatID, fmt.Sprintf("File too large. Maximum size is %d MB.", MaxFileSize/(1024*1024)))
		return
	}
	
	// Use LimitReader to enforce size limit during download
	// Read maxFileSize+1 to detect if file exceeds limit
	limitedBody := io.LimitReader(resp.Body, MaxFileSize+1)
	
	// Read into memory buffer to check actual size
	buf := &bytes.Buffer{}
	n, err := io.Copy(buf, limitedBody)
	if err != nil {
		b.sendError(ctx, msg.ChatID, "Failed to download the file. Please try again.")
		return
	}
	
	// Reject if exceeds limit (handles unknown ContentLength case)
	if n > MaxFileSize {
		b.sendError(ctx, msg.ChatID, fmt.Sprintf("File too large. Maximum size is %d MB.", MaxFileSize/(1024*1024)))
		return
	}

	title := strings.TrimSuffix(fu.Filename, ".pdf")
	title = strings.TrimSuffix(title, ".PDF")
	title = sanitizeTitle(title, 200) // SEC-03, D-04, D-06

	book, err := b.bookManager.LoadBookFromReader(ctx, buf, fu.Filename, title, "Unknown Author", 500)
	if err != nil {
		log.Printf("Failed to process uploaded book: %v", err)
		b.sendError(ctx, msg.ChatID, fmt.Sprintf("Failed to process the PDF: %v", err))
		return
	}

	b.sendMessage(ctx, msg.ChatID, fmt.Sprintf(
		"Book uploaded successfully!\n\nTitle: %s\nChunks: %d\nID: `%s`\n\nUse `!start %s` to start reading.",
		book.Title, book.TotalChunks, book.ID, book.ID,
	))
}

func (b *BotOrchestrator) cmdHelp(ctx context.Context, chatID string) {
	help := `📚 **AIBook Bot Commands**

**Book Management:**
!books - List all available books
Send a PDF file - Upload a new book

**Reading:**
!start <book-id> - Start reading a book
!next - Get the next chunk manually
!pause - Pause automatic reading
!resume - Resume automatic reading
!status - Check your reading progress
!speed <number> - Set reading speed (1-10 messages at a time)
  Example: !speed 3

**Questions:**
Just type any question about what you've read!`

	b.sendMessage(ctx, chatID, help)
}

func (b *BotOrchestrator) cmdListBooks(ctx context.Context, chatID string) {
	books, err := b.bookManager.ListBooks(ctx)
	if err != nil {
		b.sendError(ctx, chatID, "Failed to list books")
		return
	}

	if len(books) == 0 {
		b.sendMessage(ctx, chatID, "📚 No books available.\n\nPlace PDF files in the books/ folder and restart the bot to load them automatically.")
		return
	}

	var response strings.Builder
	response.WriteString("📚 **Available Books:**\n\n")

	for i, book := range books {
		fmt.Fprintf(&response, "%d. **%s** by %s\n", i+1, book.Title, book.Author)
		fmt.Fprintf(&response, "   ID: `%s`\n", book.ID)
		fmt.Fprintf(&response, "   Chunks: %d\n\n", book.TotalChunks)
	}

	b.sendMessage(ctx, chatID, response.String())
}
