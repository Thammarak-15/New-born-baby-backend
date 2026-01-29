package get_by_uid

import (
	patientRepository "new-born-baby-backend/integration/repository/patient"
)

type GetByUidService struct {
	PatientRepo patientRepository.PatientRepository
}

func NewGetByUidService(
	patientRepository *patientRepository.PatientRepository,
) *GetByUidService {
	return &GetByUidService{
		PatientRepo: *patientRepository,
	}
}
