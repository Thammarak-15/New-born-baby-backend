package controller

import (
	imageProxyController "new-born-baby-backend/controller/image_proxy"
)

type Controller struct {
	ImageProxyController *imageProxyController.ImageProxyController
}

func NewController(
	imageProxyController *imageProxyController.ImageProxyController,
) *Controller {
	return &Controller{
		ImageProxyController: imageProxyController,
	}
}
