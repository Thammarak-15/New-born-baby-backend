package imageproxy

import (
	"log"
	"net/http"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
	"strconv"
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

	c.Set("Content-Type", mime)
	c.Set("Content-Length", strconv.Itoa(len(data)))
	c.Set("Cache-Control", "private, max-age=86400")
	c.Send(data)
}
