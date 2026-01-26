package getbycaseuid

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	filesRepository "new-born-baby-backend/integration/repository/files"
	patientRepository "new-born-baby-backend/integration/repository/patient"
)

type GetByCaseUidService struct {
	FilesRepository   *filesRepository.FilesReposiory
	CasesRepository   *casesRepository.CasesRepository
	PatientRepository *patientRepository.PatientRepository
}

func NewGetByCaseUidService(
	casesRepository *casesRepository.CasesRepository,
	filesRepository *filesRepository.FilesReposiory,
	patientRepository *patientRepository.PatientRepository,

) *GetByCaseUidService {
	return &GetByCaseUidService{
		FilesRepository:   filesRepository,
		CasesRepository:   casesRepository,
		PatientRepository: patientRepository,
	}
}
