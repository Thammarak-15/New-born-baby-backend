package controller

import (
	authController "new-born-baby-backend/controller/auth"
	casesController "new-born-baby-backend/controller/cases"
	imageProxyController "new-born-baby-backend/controller/image_proxy"
	memberController "new-born-baby-backend/controller/member"
	momController "new-born-baby-backend/controller/mom"
	roleController "new-born-baby-backend/controller/role"
)

type Controller struct {
	ImageProxyController *imageProxyController.ImageProxyController
	MomController        *momController.MomController
	CasesController      *casesController.CasesController
	AuthController       *authController.AuthController
	MemberController     *memberController.MemberController
	RoleController       *roleController.RoleController
}

func NewController(
	imageProxyController *imageProxyController.ImageProxyController,
	momController *momController.MomController,
	casesController *casesController.CasesController,
	authController *authController.AuthController,
	memberController *memberController.MemberController,
	roleController *roleController.RoleController,
) *Controller {
	return &Controller{
		ImageProxyController: imageProxyController,
		MomController:        momController,
		CasesController:      casesController,
		AuthController:       authController,
		MemberController:     memberController,
		RoleController:       roleController,
	}
}
