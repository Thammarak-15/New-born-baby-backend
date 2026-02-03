package controller

import (
	authController "new-born-baby-backend/controller/auth"
	imageProxyController "new-born-baby-backend/controller/image_proxy"
	memberController "new-born-baby-backend/controller/member"
	roleController "new-born-baby-backend/controller/role"
)

type Controller struct {
	ImageProxyController *imageProxyController.ImageProxyController
	AuthController       *authController.AuthController
	MemberController     *memberController.MemberController
	RoleController       *roleController.RoleController
}

func NewController(
	imageProxyController *imageProxyController.ImageProxyController,
	authController *authController.AuthController,
	memberController *memberController.MemberController,
	roleController *roleController.RoleController,
) *Controller {
	return &Controller{
		ImageProxyController: imageProxyController,
		AuthController:       authController,
		MemberController:     memberController,
		RoleController:       roleController,
	}
}
