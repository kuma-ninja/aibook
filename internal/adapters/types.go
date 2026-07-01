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

	// Action is set when the message is an interactive reply (e.g. a tapped
	// WhatsApp button). It carries the button's ID so handlers can dispatch
	// deterministically without going through the intent router. Empty for
	// ordinary text/file messages.
	Action string
}

// ReplyButton is a tappable quick-reply button. It maps to WhatsApp interactive
// reply buttons; platforms that don't support buttons ignore these and send the
// message Text only.
type ReplyButton struct {
	// ID is echoed back as IncomingMessage.Action when the button is tapped
	// (WhatsApp caps this at 256 chars).
	ID string
	// Title is the visible label (WhatsApp caps this at 20 chars).
	Title string
}

// OutgoingMessage represents a message to be sent to a platform
type OutgoingMessage struct {
	// ChatID is where to send the message
	ChatID string

	// Text is the message content
	Text string

	// ReplyToMessageID optionally specifies a message to reply to
	ReplyToMessageID string

	// Buttons, when non-empty, requests interactive reply buttons under the
	// message. Only WhatsApp renders these; other adapters send Text only.
	// WhatsApp allows at most 3 buttons and a body of ~1024 chars.
	Buttons []ReplyButton
}
