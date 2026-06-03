package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// TelegramAdapter implements MessagingClient for Telegram
type TelegramAdapter struct {
	token     string
	handler   func(msg IncomingMessage)
	mu        sync.RWMutex
	connected bool
	bot       *tgbotapi.BotAPI
	stopCh    chan struct{}
}

func NewTelegramAdapter(token string) (*TelegramAdapter, error) {
	if token == "" {
		return nil, fmt.Errorf("telegram token cannot be empty")
	}

	return &TelegramAdapter{
		token: token,
	}, nil
}

// GetPlatform returns the platform type
func (t *TelegramAdapter) GetPlatform() Platform {
	return PlatformTelegram
}

// Connect establishes connection to Telegram
func (t *TelegramAdapter) Connect(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if t.connected {
		return fmt.Errorf("already connected")
	}
	bot, err := tgbotapi.NewBotAPI(t.token)
	if err != nil {
		return fmt.Errorf("failed to create telegram bot: %w", err)
	}
	t.bot = bot
	t.connected = true
	t.stopCh = make(chan struct{})
	config := tgbotapi.NewUpdate(0)
	config.Timeout = 60
	updates := bot.GetUpdatesChan(config)
	go t.pollUpdates(updates)

	return nil
}

// Disconnect establishes connection to Telegram
func (t *TelegramAdapter) Disconnect(ctx context.Context) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if !t.connected {
		return fmt.Errorf("cannot disconnect if not connected")
	}

	t.bot.StopReceivingUpdates()
	close(t.stopCh)
	t.connected = false
	t.bot = nil
	return nil
}

// SendMessage establishes connection to Telegram
func (t *TelegramAdapter) SendMessage(ctx context.Context, msg OutgoingMessage) error {
	if t.bot == nil {
		return fmt.Errorf("telegram not connected")
	}

	chatId, err := strconv.ParseInt(msg.ChatID, 10, 64)
	if err != nil {
		return fmt.Errorf("failed to parse chat ID %q: %w", msg.ChatID, err)
	}
	formattedMsg := tgbotapi.NewMessage(chatId, msg.Text)
	_, err = t.bot.Send(formattedMsg)
	if err != nil {
		return fmt.Errorf("failed to send telegram message: %w", err)
	}

	return nil
}

// OnMessage establishes connection to Telegram
func (t *TelegramAdapter) OnMessage(handler func(msg IncomingMessage)) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.handler = handler
}

func (t *TelegramAdapter) pollUpdates(updates tgbotapi.UpdatesChannel) {
	for {
		select {
		case <-t.stopCh:
			return
		case update := <-updates:
			if update.Message != nil {
				t.handleTelegramMessage(update.Message)
			}
		}
	}
}

func (t *TelegramAdapter) handleTelegramMessage(m *tgbotapi.Message) {
	t.mu.RLock()
	handler := t.handler
	t.mu.RUnlock()

	if handler == nil {
		return
	}

	msg := IncomingMessage{
		ChatID:    fmt.Sprintf("%d", m.Chat.ID),
		UserID:    fmt.Sprintf("%d", m.From.ID),
		Username:  m.From.UserName,
		Text:      m.Text,
		Timestamp: time.Unix(int64(m.Date), 0),
		Platform:  PlatformTelegram,
		IsCommand: m.IsCommand(),
	}

	if m.Document != nil && m.Document.MimeType == "application/pdf" {
		const maxFileSize = 20 * 1024 * 1024 // 20MB Telegram bot API limit

		log.Printf("PDF received: name=%q size=%d fileID=%s", m.Document.FileName, m.Document.FileSize, m.Document.FileID)

		if m.Document.FileSize > maxFileSize {
			if _, err := t.bot.Send(tgbotapi.NewMessage(m.Chat.ID, "File too large. Telegram limits bot downloads to 20MB. Please compress the PDF and try again.")); err != nil {
				log.Printf("failed to send file-too-large message: %v", err)
			}
			return
		}

		// Retry up to 3 times — Telegram CDN occasionally needs a moment after upload
		var fileURL string
		var err error
		for attempt := 1; attempt <= 3; attempt++ {
			fileURL, err = t.resolveFileURL(m.Document.FileID)
			if err == nil {
				break
			}
			log.Printf("getFile attempt %d/3 failed: %v", attempt, err)
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}

		if err != nil {
			log.Printf("failed to resolve telegram file URL after retries: %v", err)
			if _, sErr := t.bot.Send(tgbotapi.NewMessage(m.Chat.ID, fmt.Sprintf("Failed to access the file after 3 attempts (%v). Please try sending it again.", err))); sErr != nil {
				log.Printf("failed to send file-error message: %v", sErr)
			}
			return
		}

		msg.FileUpload = &FileUpload{
			Filename: m.Document.FileName,
			URL:      fileURL,
			MimeType: m.Document.MimeType,
			Size:     int64(m.Document.FileSize),
		}
	}

	handler(msg)
}

func (t *TelegramAdapter) resolveFileURL(fileID string) (string, error) {
	// Call getFile directly via HTTP to avoid any library-level issues
	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/getFile?file_id=%s", t.token, fileID)

	// Set 10-second timeout for file metadata resolution
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("http request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	var result struct {
		OK     bool `json:"ok"`
		Result struct {
			FilePath string `json:"file_path"`
		} `json:"result"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}
	if !result.OK {
		return "", fmt.Errorf("telegram api error: %s", result.Description)
	}

	downloadURL := fmt.Sprintf("https://api.telegram.org/file/bot%s/%s", t.token, result.Result.FilePath)
	return downloadURL, nil
}

// SendTyping to inform and humanize the interation
func (t *TelegramAdapter) SendTyping(ctx context.Context, chatID string) error {
	if t.bot == nil {
		return fmt.Errorf("telegram not connected")
	}

	chatId, err := strconv.ParseInt(chatID, 10, 64)
	if err != nil {
		return fmt.Errorf("failed to parse chat ID %q: %w", chatID, err)
	}
	typeAction := tgbotapi.NewChatAction(chatId, tgbotapi.ChatTyping)
	_, err = t.bot.Request(typeAction)
	if err != nil {
		return fmt.Errorf("failed to send typing action to telegram: %w", err)
	}

	return nil
}
