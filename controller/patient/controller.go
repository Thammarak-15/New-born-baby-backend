package patient

import (
	patientService "new-born-baby-backend/core/patient"
)

type PatientController struct {
	PatientService *patientService.PatientService
}

func NewPatientController(
	patientService *patientService.PatientService,
) *PatientController {
	return &PatientController{
		PatientService: patientService,
	}
}
