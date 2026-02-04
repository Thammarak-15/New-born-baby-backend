package file

import (
	"io"
	"mime/multipart"
	"net/http"
	"strings"
)

func CheckFileType(fileHeader *multipart.FileHeader) (mainType string, mime string, err error) {
	file, err := fileHeader.Open()
	if err != nil {
		return "", "", err
	}
	defer file.Close()

	// อ่าน header 512 bytes (ตาม RFC)
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "", "", err
	}

	mimeType := http.DetectContentType(buffer[:n])

	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return "image", mimeType, nil
	case strings.HasPrefix(mimeType, "video/"):
		return "video", mimeType, nil
	default:
		return "unknown", mimeType, nil
	}
}
