package core

import (
	imageProxyService "new-born-baby-backend/core/image_proxy"
)

type Factory struct {
	ImageProxyServices *imageProxyService.ImageProxyService
}

func NewFactory(imageProxyServices *imageProxyService.ImageProxyService) *Factory {
	return &Factory{
		ImageProxyServices: imageProxyServices,
	}
}
