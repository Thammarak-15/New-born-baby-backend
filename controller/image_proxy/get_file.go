package imageproxy

import (
	"fmt"
	"log"
	"net/http"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
	"strconv"
	"strings"
)

func (ctrl *ImageProxyController) GetFile(c ctx.Context) {
	result := responseapi.Result{}

	data, mime, err := ctrl.ImageProxyService.GetFile.Handler(c)
	if err != nil {
		log.Println("image proxy handler error:", err)
		result.SetInternalServerError()
		c.SendResponse(http.StatusInternalServerError, result)
		return
	}

	if data == nil {
		result.SetUnAuth()
		c.SendResponse(http.StatusUnauthorized, result)
		return
	}
	// Handle Range Request
	rangeHeader := c.Get("Range")
	if rangeHeader != "" {
		fileSize := int64(len(data))
		var start, end int64

		if strings.HasPrefix(rangeHeader, "bytes=") {
			ranges := strings.Split(strings.TrimPrefix(rangeHeader, "bytes="), "-")
			if len(ranges) == 2 {
				var err error
				start, err = strconv.ParseInt(ranges[0], 10, 64)
				if err != nil {
					start = 0
				}
				if ranges[1] != "" {
					end, err = strconv.ParseInt(ranges[1], 10, 64)
					if err != nil {
						end = fileSize - 1
					}
				} else {
					end = fileSize - 1
				}
			}
		}

		if start > end || start < 0 || end >= fileSize {
			c.SetStatus(http.StatusRequestedRangeNotSatisfiable)
			return
		}

		chunkSize := end - start + 1
		c.SetStatus(http.StatusPartialContent)
		c.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileSize))
		c.Set("Accept-Ranges", "bytes")
		c.Set("Content-Length", strconv.FormatInt(chunkSize, 10))
		c.Set("Content-Type", mime)
		c.Set("Cache-Control", "private, max-age=86400")

		c.Send(data[start : end+1])
		return
	}

	c.Set("Content-Type", mime)
	c.Set("Content-Length", strconv.Itoa(len(data)))
	c.Set("Accept-Ranges", "bytes")
	c.Set("Cache-Control", "private, max-age=86400")
	c.Send(data)
}
