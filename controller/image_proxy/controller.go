package imageproxy

import (
	imageProxyCore "new-born-baby-backend/core/image_proxy"
)

type ImageProxyController struct {
	ImageProxyService *imageProxyCore.ImageProxyService
}

func NewImageProxyController(
	imageProxyService *imageProxyCore.ImageProxyService,
) *ImageProxyController {
	return &ImageProxyController{
		ImageProxyService: imageProxyService,
	}
}
