package core

// MaxFileSize is the maximum allowed size for uploaded PDF files.
// Set to 20MB to respect Telegram Bot API limits (the most restrictive platform).
// WhatsApp Business API supports larger files, but we standardize on 20MB for consistency.
const MaxFileSize int64 = 20 * 1024 * 1024 // 20 MB
