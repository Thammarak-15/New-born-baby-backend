package delete_by_uid

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	childrenRepository "new-born-baby-backend/integration/repository/children"
)

type DeleteCaseService struct {
	CasesRepository    *casesRepository.CasesRepository
	ChildrenRepository *childrenRepository.ChildrenRepository
}

func NewDeleteCaseService(
	casesRepository *casesRepository.CasesRepository,
	childrenRepository *childrenRepository.ChildrenRepository,
) *DeleteCaseService {
	return &DeleteCaseService{
		CasesRepository:    casesRepository,
		ChildrenRepository: childrenRepository,
	}
}
