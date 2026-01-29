package list

import (
	patientRepository "new-born-baby-backend/integration/repository/patient"
)

type ListPatientService struct {
	// ✅ ลบ * ออก (เพราะเป็น Interface)
	PatientRepo patientRepository.PatientRepository
}

func NewListPatientService(
	// ✅ ลบ * ออก (เพราะเป็น Interface)
	patientRepository *patientRepository.PatientRepository,
) *ListPatientService {
	return &ListPatientService{
		PatientRepo: *patientRepository,
	}
}
