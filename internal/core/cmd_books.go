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

// Interactive button action IDs. Nav buttons encode the target page as
// "books:<category>:<page>"; the categories button is a fixed ID.
const (
	actionBooksPrefix = "books:"
	actionCategories  = "categories"
	actionNext        = "next" // tapped after a chunk to continue reading
)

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
		response.WriteString("\n")
	}

	fmt.Fprintf(&response, msgPageFooterF, page, totalPages, total)

	b.sendMessageWithButtons(ctx, chatID, response.String(),
		fmt.Sprintf(msgNavPromptF, page, totalPages),
		navButtons(category, page, totalPages))
}

// navButtons builds the reply buttons shown under a book-list page:
// ◀ Anterior (when not on page 1), Próxima ▶ (when more pages remain), and
// 📂 Categorias. WhatsApp allows at most 3 buttons; this never exceeds that.
func navButtons(category string, page, totalPages int) []adapters.ReplyButton {
	navID := func(p int) string {
		return fmt.Sprintf("%s%s:%d", actionBooksPrefix, category, p)
	}
	var buttons []adapters.ReplyButton
	if page > 1 {
		buttons = append(buttons, adapters.ReplyButton{ID: navID(page - 1), Title: msgBtnPrev})
	}
	if page < totalPages {
		buttons = append(buttons, adapters.ReplyButton{ID: navID(page + 1), Title: msgBtnNext})
	}
	buttons = append(buttons, adapters.ReplyButton{ID: actionCategories, Title: msgBtnCategories})
	return buttons
}

// cmdListCategories replies with the distinct categories visible to the user so
// they can filter via "listar <categoria>". Rendered as text because a library
// can have more categories than WhatsApp's 3-button limit.
func (b *BotOrchestrator) cmdListCategories(ctx context.Context, user *repository.User, chatID string) {
	categories, err := b.bookManager.ListCategoriesVisibleToUser(ctx, user.ID)
	if err != nil {
		b.sendError(ctx, chatID, msgErrListBooks)
		return
	}

	if len(categories) == 0 {
		b.sendMessage(ctx, chatID, msgNoCategories)
		return
	}

	var response strings.Builder
	response.WriteString(msgCategoriesHeader)
	for _, c := range categories {
		fmt.Fprintf(&response, msgCategoryItemF, c)
	}
	response.WriteString(msgCategoriesFooter)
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
		response.WriteString("\n")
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
