package adapters

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
)

// DiscordAdapter implements MessagingClient for Discord
type DiscordAdapter struct {
	token   string
	session *discordgo.Session
	handler func(msg IncomingMessage)
	mu      sync.RWMutex
}

// NewDiscordAdapter creates a new Discord adapter
func NewDiscordAdapter(token string) (*DiscordAdapter, error) {
	if token == "" {
		return nil, fmt.Errorf("discord token cannot be empty")
	}

	return &DiscordAdapter{
		token: token,
	}, nil
}

// Connect establishes connection to Discord
func (d *DiscordAdapter) Connect(ctx context.Context) error {
	session, err := discordgo.New("Bot " + d.token)
	if err != nil {
		return fmt.Errorf("failed to create discord session: %w", err)
	}

	// Set up intents
	session.Identify.Intents = discordgo.IntentsGuildMessages |
		discordgo.IntentsDirectMessages |
		discordgo.IntentsMessageContent

	// Register message handler
	session.AddHandler(d.onDiscordMessage)

	// Open connection
	if err := session.Open(); err != nil {
		return fmt.Errorf("failed to open discord connection: %w", err)
	}

	d.session = session
	return nil
}

// Disconnect closes the Discord connection
func (d *DiscordAdapter) Disconnect(ctx context.Context) error {
	if d.session != nil {
		return d.session.Close()
	}
	return nil
}

// SendMessage sends a message to Discord
func (d *DiscordAdapter) SendMessage(ctx context.Context, msg OutgoingMessage) error {
	if d.session == nil {
		return fmt.Errorf("discord session not connected")
	}

	_, err := d.session.ChannelMessageSend(msg.ChatID, msg.Text)
	if err != nil {
		return fmt.Errorf("failed to send discord message: %w", err)
	}

	return nil
}

// SendTyping sends a typing indicator to Discord
func (d *DiscordAdapter) SendTyping(ctx context.Context, chatID string) error {
	if d.session == nil {
		return fmt.Errorf("discord session not connected")
	}

	err := d.session.ChannelTyping(chatID)
	if err != nil {
		return fmt.Errorf("failed to send typing indicator: %w", err)
	}

	return nil
}

// OnMessage registers a handler for incoming messages
func (d *DiscordAdapter) OnMessage(handler func(msg IncomingMessage)) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.handler = handler
}

// GetPlatform returns the platform type
func (d *DiscordAdapter) GetPlatform() Platform {
	return PlatformDiscord
}

// onDiscordMessage handles incoming Discord messages
func (d *DiscordAdapter) onDiscordMessage(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Ignore messages from bots (including ourselves)
	if m.Author.Bot {
		return
	}

	d.mu.RLock()
	handler := d.handler
	d.mu.RUnlock()

	if handler == nil {
		return
	}

	// Convert Discord message to our normalized format
	msg := IncomingMessage{
		ChatID:    m.ChannelID,
		UserID:    m.Author.ID,
		Username:  m.Author.Username,
		Text:      m.Content,
		Timestamp: time.Now(),
		Platform:  PlatformDiscord,
		IsCommand: strings.HasPrefix(m.Content, "!") || strings.HasPrefix(m.Content, "/"),
	}

	for _, a := range m.Attachments {
		if strings.HasSuffix(strings.ToLower(a.Filename), ".pdf") {
			msg.FileUpload = &FileUpload{
				Filename: a.Filename,
				URL:      a.URL,
				MimeType: "application/pdf",
				Size:     int64(a.Size),
			}
			break
		}
	}

	// Call the registered handler
	handler(msg)
}
