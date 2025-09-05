package policy

const (
	MaxTextRunes       = 4000     // max message length (characters, not bytes)
	MaxMentions        = 10       // @mentions per message
	MaxAttachments     = 5        // attachments per message
	MaxJSONBytesHTTP   = 64 << 10 // 64KB request body for HTTP
	MaxWSMessageBytes  = 64 << 10 // 64KB per WS frame/message
	MaxFilenameBytes   = 255
	MaxAttachmentBytes = 50 << 20 // 50MB per file (enforced at presign/upload)
)

var AllowedMIMEs = map[string]bool{
	"image/png":       true,
	"image/jpeg":      true,
	"image/webp":      true,
	"video/mp4":       true,
	"application/pdf": true,
	// add more as needed
}
