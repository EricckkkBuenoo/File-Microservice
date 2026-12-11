package file

import "github.com/EricckkkBuenoo/File-Microservice/src/internal/domain/enums"

type UploadFileMetadataCommand struct {
	description string `json:"description" binding:"required"`
	size        int64 `json:"size" binding:"required"`
	status      enums.FileStatus `json:"status" binding:"required"`
	mime_type   string `json:"mime_type" binding:"required"`
}