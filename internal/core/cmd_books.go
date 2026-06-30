package core

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/kuma-ninja/aibook/internal/adapters"
	"github.com/kuma-ninja/aibook/internal/repository"
	"github.com/kuma-ninja/aibook/internal/service"
)

func (b *BotOrchestrator) cmdHelp(ctx context.Context, chatID string) {
	help := msgHelp
	if b.ingestion != nil {
		help += msgHelpUploads
	}
	b.sendMessage(ctx, chatID, help)
}

func (b *BotOrchestrator) cmdListBooks(ctx context.Context, user *repository.User, chatID string) {
	b.cmdListBooksPaginated(ctx, user, chatID, "", 1)
}

const booksPageSize = 10

func (b *BotOrchestrator) cmdListBooksPaginated(ctx context.Context, user *repository.User, chatID, category string, page int) {
	books, total, err := b.bookManager.ListVisibleToUserPaginated(ctx, user.ID, category, page, booksPageSize)
	if err != nil {
		b.sendError(ctx, chatID, msgErrListBooks)
		return
	}

	if total == 0 {
		if category != "" {
			b.sendMessage(ctx, chatID, fmt.Sprintf(msgNoBooksInCategoryF, category))
		} else {
			b.sendMessage(ctx, chatID, msgNoBooksAvailable)
		}
		return
	}

	totalPages := (total + booksPageSize - 1) / booksPageSize
	if page > totalPages {
		page = totalPages
	}

	var response strings.Builder
	if category != "" {
		fmt.Fprintf(&response, msgAvailableBooksHeaderCategoryF, category)
	} else {
		response.WriteString(msgAvailableBooksHeader)
	}

	startIdx := (page - 1) * booksPageSize
	for i, book := range books {
		tag := ""
		if book.OwnerUserID != nil {
			tag = " 🔒"
		}
		fmt.Fprintf(&response, msgBookItemF, startIdx+i+1, book.Title, tag, book.Author)
		if book.Category != "" {
			fmt.Fprintf(&response, msgBookCategoryF, book.Category)
		}
		fmt.Fprintf(&response, msgBookChunksF, book.TotalChunks)
	}

	fmt.Fprintf(&response, msgPageFooterF, page, totalPages, total)

	b.sendMessage(ctx, chatID, response.String())
}

func (b *BotOrchestrator) cmdSearchBooks(ctx context.Context, user *repository.User, chatID, query string) {
	query = strings.TrimSpace(query)
	if query == "" {
		b.sendMessage(ctx, chatID, msgSearchEmpty)
		return
	}

	books, err := b.bookManager.SearchVisibleToUser(ctx, user.ID, query, booksPageSize)
	if err != nil {
		b.sendError(ctx, chatID, msgErrListBooks)
		return
	}

	if len(books) == 0 {
		b.sendMessage(ctx, chatID, fmt.Sprintf(msgNoBookMatchF, query))
		return
	}

	var response strings.Builder
	fmt.Fprintf(&response, msgSearchResultsHeaderF, query, len(books))

	for i, book := range books {
		tag := ""
		if book.OwnerUserID != nil {
			tag = " 🔒"
		}
		fmt.Fprintf(&response, msgBookItemF, i+1, book.Title, tag, book.Author)
		if book.Category != "" {
			fmt.Fprintf(&response, msgBookCategoryF, book.Category)
		}
		fmt.Fprintf(&response, msgBookChunksF, book.TotalChunks)
	}

	response.WriteString(msgSearchFooter)
	b.sendMessage(ctx, chatID, response.String())
}

// handleFileUpload forwards a WhatsApp-delivered PDF to the ingestion service
// and replies to the user with success or failure.
//
// The adapter has already downloaded the file to msg.FileUpload.URL (a local
// temp path); we own its lifetime from here and remove it when done.
func (b *BotOrchestrator) handleFileUpload(ctx context.Context, user *repository.User, msg adapters.IncomingMessage) {
	fu := msg.FileUpload
	defer func() {
		// Adapter contract: temp file path is the caller's to clean up.
		if fu.URL != "" {
			_ = os.Remove(fu.URL)
		}
	}()

	log.Printf("📎 Upload from %s (%s): %s (%d bytes, %s)",
		user.Username, user.ID, fu.Filename, fu.Size, fu.MimeType)

	if b.ingestion == nil {
		b.sendMessage(ctx, msg.ChatID, msgUploadsNotEnabled)
		return
	}

	if !isPDFUpload(fu) {
		b.sendMessage(ctx, msg.ChatID, msgOnlyPDF)
		return
	}

	b.sendMessage(ctx, msg.ChatID, fmt.Sprintf(msgAddingToLibraryF, titleFromFilename(fu.Filename)))

	ownerID := user.ID
	result, err := b.ingestion.Ingest(ctx, service.IngestRequest{
		PDFPath:     fu.URL,
		Filename:    fu.Filename,
		Title:       titleFromFilename(fu.Filename),
		Author:      "",
		OwnerUserID: &ownerID,
	})
	if err != nil {
		log.Printf("❌ Ingestion failed for %s/%s: %v", user.ID, fu.Filename, err)
		b.sendError(ctx, msg.ChatID, msgErrProcessPDF)
		return
	}

	b.sendMessage(ctx, msg.ChatID, fmt.Sprintf(
		msgAddedToLibraryF,
		result.Title, result.Chunks, result.Title,
	))
}

// isPDFUpload returns true when the file looks like a PDF — by MIME type or
// extension. Messaging platforms vary in what they populate.
func isPDFUpload(fu *adapters.FileUpload) bool {
	if fu == nil {
		return false
	}
	if strings.EqualFold(fu.MimeType, "application/pdf") {
		return true
	}
	return strings.HasSuffix(strings.ToLower(fu.Filename), ".pdf")
}

// titleFromFilename strips a trailing .pdf and trims whitespace.
func titleFromFilename(filename string) string {
	name := strings.TrimSpace(filename)
	if i := strings.LastIndex(name, "."); i > 0 {
		name = name[:i]
	}
	if name == "" {
		name = msgUntitled
	}
	return name
}
