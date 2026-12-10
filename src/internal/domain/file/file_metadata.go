package file

import (
	"github.com/EricckkkBuenoo/File-Microservice/src/internal/domain"
	"github.com/EricckkkBuenoo/File-Microservice/src/internal/domain/enums"
	"github.com/EricckkkBuenoo/File-Microservice/src/internal/domain/file/value_objects"
)
type FileMetadata struct{
	domain.Entity 
	description string
	size int64
	status enums.FileStatus 
	mime_type valueobjects.MimeType 
}