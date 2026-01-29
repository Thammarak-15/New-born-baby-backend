package update_by_uid

import (
	patientRepository "new-born-baby-backend/integration/repository/patient"
)

type UpdateByUidService struct {
	PatientRepo *patientRepository.PatientRepository
}

func NewUpdateByUidService(
	patientRepo *patientRepository.PatientRepository,
) *UpdateByUidService {
	return &UpdateByUidService{
		PatientRepo: patientRepo,
	}
}
