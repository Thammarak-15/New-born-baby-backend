package create

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	childrenRepository "new-born-baby-backend/integration/repository/children"
	filesRepository "new-born-baby-backend/integration/repository/files"
)

type CreateService struct {
	CasesRepository    *casesRepository.CasesRepository
	FilesRepository    *filesRepository.FilesRepository
	ChildrenRepository *childrenRepository.ChildrenRepository
}

func NewCreateService(
	casesRepository *casesRepository.CasesRepository,
	filesRepository *filesRepository.FilesRepository,
	childrenRepository *childrenRepository.ChildrenRepository,
) *CreateService {
	return &CreateService{
		CasesRepository:    casesRepository,
		FilesRepository:    filesRepository,
		ChildrenRepository: childrenRepository,
	}
}
