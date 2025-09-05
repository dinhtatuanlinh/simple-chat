package validation

import (
	"errors"
	"github.com/dinhtatuanlinh/simple-chat/internal/model"
	"strings"
	"unicode/utf8"

	"github.com/dinhtatuanlinh/simple-chat/internal/policy"
	"github.com/go-playground/validator/v10"
)

var V = validator.New()

// Additional programmatic checks that tags don't cover well
func ValidateMessageText(text string) error {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		// Allow empty text only if there are attachments — enforce in handler where you have both
		return nil
	}
	if utf8.RuneCountInString(trimmed) > policy.MaxTextRunes {
		return errors.New("text too long")
	}
	return nil
}

func ValidateAttachmentsMimeAndSize(att InAttachmentLike) error {
	// You cannot fully trust client on size/mime—also re-validate at presign/upload.
	// Here, at least whitelist mimetypes if present.
	if ct := att.GetContentType(); ct != nil {
		if !policy.AllowedMIMEs[*ct] {
			return errors.New("unsupported mime type")
		}
	}
	if fn := att.GetFilename(); fn != nil && len(*fn) > policy.MaxFilenameBytes {
		return errors.New("filename too long")
	}
	return nil
}

// Small interface so we can validate both DTO and internal models
type InAttachmentLike interface {
	GetContentType() *string
	GetFilename() *string
}

type WSAttachment struct{ model.InAttachment }

func (a WSAttachment) GetContentType() *string { return a.ContentType }
func (a WSAttachment) GetFilename() *string    { return a.Filename }
