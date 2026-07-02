package core

// MaxFileSize is the maximum allowed size for uploaded PDF files.
//
// Actual enforcement lives in each adapter (adapters can't import core), so this
// is the documented target rather than the value read at runtime:
//   - WhatsApp: 50MB (WhatsApp Cloud API allows up to 100MB for documents)
//   - Telegram: 20MB — a hard Bot API limit on bot file downloads, cannot be raised
const MaxFileSize int64 = 50 * 1024 * 1024 // 50 MB
