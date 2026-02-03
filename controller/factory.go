package controller

import (
	authController "new-born-baby-backend/controller/auth"
	casesController "new-born-baby-backend/controller/cases"
	imageProxyController "new-born-baby-backend/controller/image_proxy"
	memberController "new-born-baby-backend/controller/member"
	patientController "new-born-baby-backend/controller/patient"
	roleController "new-born-baby-backend/controller/role"
)

type Controller struct {
	ImageProxyController *imageProxyController.ImageProxyController
	PatientController    *patientController.PatientController
	CasesController      *casesController.CasesController
	AuthController       *authController.AuthController
	MemberController     *memberController.MemberController
	RoleController       *roleController.RoleController
}

func NewController(
	imageProxyController *imageProxyController.ImageProxyController,
	patientController *patientController.PatientController,
	casesController *casesController.CasesController,
	authController *authController.AuthController,
	memberController *memberController.MemberController,
	roleController *roleController.RoleController,
) *Controller {
	return &Controller{
		ImageProxyController: imageProxyController,
		PatientController:    patientController,
		CasesController:      casesController,
		AuthController:       authController,
		MemberController:     memberController,
		RoleController:       roleController,
	}
}
