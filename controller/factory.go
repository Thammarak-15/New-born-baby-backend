package controller

import (
	casesController "new-born-baby-backend/controller/cases"
	imageProxyController "new-born-baby-backend/controller/image_proxy"
	patientController "new-born-baby-backend/controller/patient"
)

type Controller struct {
	ImageProxyController *imageProxyController.ImageProxyController
	PatientController    *patientController.PatientController
	CasesController      *casesController.CasesController
}

func NewController(
	imageProxyController *imageProxyController.ImageProxyController,
	patientController *patientController.PatientController,
	casesController *casesController.CasesController,
) *Controller {
	return &Controller{
		ImageProxyController: imageProxyController,
		PatientController:    patientController,
		CasesController:      casesController,
	}
}
