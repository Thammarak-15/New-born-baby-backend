package repository

import (
	casesRepo "new-born-baby-backend/integration/repository/cases"
	filesRepo "new-born-baby-backend/integration/repository/files"
	patientRepo "new-born-baby-backend/integration/repository/patient"
)

type Repository struct {
	CasesRepository   *casesRepo.CasesRepository
	FilesRepository   *filesRepo.FilesReposiory
	PatientRepository *patientRepo.PatientRepository
}

func New(casesRepository *casesRepo.CasesRepository,
	filesRepository *filesRepo.FilesReposiory,
	patientRepository *patientRepo.PatientRepository) *Repository {
	return &Repository{
		CasesRepository:   casesRepository,
		FilesRepository:   filesRepository,
		PatientRepository: patientRepository,
	}
}
