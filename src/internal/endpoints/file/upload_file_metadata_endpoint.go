package file

import (
	"github.com/EricckkkBuenoo/File-Microservice/src/internal/application/file"
	"github.com/gin-gonic/gin"
)

func uploadFileMetadataEndpoint(context *gin.Context) {
	var command file.UploadFileMetadataCommand 
	if err := context.ShouldBindJSON(command)
}
