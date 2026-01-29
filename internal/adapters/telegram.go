package adapters

import (
	"context"
	"fmt"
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

	handler(msg)
}
