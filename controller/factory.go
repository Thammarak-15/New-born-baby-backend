package controller

import (
	imageProxyController "new-born-baby-backend/controller/image_proxy"
	patientController "new-born-baby-backend/controller/patient"
)

type Controller struct {
	ImageProxyController *imageProxyController.ImageProxyController
	PatientController    *patientController.PatientController
}

func NewController(
	imageProxyController *imageProxyController.ImageProxyController,
	patientController *patientController.PatientController,
) *Controller {
	return &Controller{
		ImageProxyController: imageProxyController,
		PatientController:    patientController,
	}
}
