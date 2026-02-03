package create

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	filesRepository "new-born-baby-backend/integration/repository/files"
)

type CreateCaseService struct {
	CasesRepository *casesRepository.CasesRepository
	FilesRepository *filesRepository.FilesReposiory
}

func NewCreateCaseService(
	casesRepository *casesRepository.CasesRepository,
	filesRepository *filesRepository.FilesReposiory,
) *CreateCaseService {
	return &CreateCaseService{
		CasesRepository: casesRepository,
		FilesRepository: filesRepository,
	}
}
