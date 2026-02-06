package create

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	childrenRepository "new-born-baby-backend/integration/repository/children"
	filesRepository "new-born-baby-backend/integration/repository/files"
)

type CreateCaseService struct {
	CasesRepository    *casesRepository.CasesRepository
	FilesRepository    *filesRepository.FilesRepository
	ChildrenRepository *childrenRepository.ChildrenRepository
}

func NewCreateCaseService(
	casesRepository *casesRepository.CasesRepository,
	filesRepository *filesRepository.FilesRepository,
	childrenRepository *childrenRepository.ChildrenRepository,
) *CreateCaseService {
	return &CreateCaseService{
		CasesRepository:    casesRepository,
		FilesRepository:    filesRepository,
		ChildrenRepository: childrenRepository,
	}
}
