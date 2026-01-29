package delete_by_uid

import (
	patientRepository "new-born-baby-backend/integration/repository/patient"
)

type DeleteByUidService struct {
	PatientRepository *patientRepository.PatientRepository
}

func NewDeleteByUidService(
	patientRepository *patientRepository.PatientRepository,
) *DeleteByUidService {
	return &DeleteByUidService{
		PatientRepository: patientRepository,
	}
}
