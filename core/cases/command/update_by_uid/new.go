package update

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	childrenRepository "new-born-baby-backend/integration/repository/children"
)

type UpdateCaseService struct {
	CasesRepository    *casesRepository.CasesRepository
	ChildrenRepository *childrenRepository.ChildrenRepository
}

func NewUpdateCaseService(
	casesRepository *casesRepository.CasesRepository,
	childrenRepository *childrenRepository.ChildrenRepository,
) *UpdateCaseService {
	return &UpdateCaseService{
		CasesRepository:    casesRepository,
		ChildrenRepository: childrenRepository,
	}
}
