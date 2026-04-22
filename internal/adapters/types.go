package adapters

import "time"

// Platform represents the messaging platform being used
type Platform string

const (
	PlatformDiscord  Platform = "discord"
	PlatformTelegram Platform = "telegram"
	PlatformWhatsApp Platform = "whatsapp"
)

// FileUpload represents a file attached to an incoming message
type FileUpload struct {
	Filename string // original filename
	URL      string // direct download URL (already resolved by the adapter)
	MimeType string
	Size     int64
}

// IncomingMessage represents a normalized message from any platform
type IncomingMessage struct {
	// ChatID is the channel/chat/conversation identifier
	ChatID string

	// UserID is the unique identifier for the user who sent the message
	UserID string

	// Username is the display name of the user (optional)
	Username string

	// Text is the message content
	Text string

	// Timestamp is when the message was sent
	Timestamp time.Time

	// Platform identifies which messaging platform this came from
	Platform Platform

	// IsCommand indicates if this is a bot command (starts with /, !)
	IsCommand bool

	// FileUpload is set when the message contains a file attachment
	FileUpload *FileUpload
}

// OutgoingMessage represents a message to be sent to a platform
type OutgoingMessage struct {
	// ChatID is where to send the message
	ChatID string
	
	// Text is the message content
	Text string
	
	// ReplyToMessageID optionally specifies a message to reply to
	ReplyToMessageID string
}
