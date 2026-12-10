package valueobjects

import (
	"errors"
	"mime"
	"strings"
)

type MimeType struct {
	value string
}

func Create(value string) (MimeType, error) {
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil ||
		!strings.Contains(mediaType, "/") ||
		strings.Contains(mediaType, "*") {
		return MimeType{} ,errors.New("invalid mimetype")
	}
	return MimeType{value: mediaType}, nil
}
