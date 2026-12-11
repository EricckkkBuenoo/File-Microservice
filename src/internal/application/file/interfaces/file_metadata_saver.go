package interfaces

import(
	"github.com/EricckkkBuenoo/File-Microservice/src/internal/domain/file"
)

type FileMetadataSaver interface{
	save(fileMetadata file.FileMetadata) ()
}