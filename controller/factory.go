package controller

import (
	authController "new-born-baby-backend/controller/auth"
	imageProxyController "new-born-baby-backend/controller/image_proxy"
	memberController "new-born-baby-backend/controller/member"
	patientController "new-born-baby-backend/controller/patient"
	roleController "new-born-baby-backend/controller/role"
)

type Controller struct {
	ImageProxyController *imageProxyController.ImageProxyController
	PatientController    *patientController.PatientController
	AuthController       *authController.AuthController
	MemberController     *memberController.MemberController
	RoleController       *roleController.RoleController
}

func NewController(
	imageProxyController *imageProxyController.ImageProxyController,
	patientController *patientController.PatientController,
	authController *authController.AuthController,
	memberController *memberController.MemberController,
	roleController *roleController.RoleController,
) *Controller {
	return &Controller{
		ImageProxyController: imageProxyController,
		PatientController:    patientController,
		AuthController:       authController,
		MemberController:     memberController,
		RoleController:       roleController,
	}
}
