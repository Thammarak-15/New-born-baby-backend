package update

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	childrenRepository "new-born-baby-backend/integration/repository/children"
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type UpdateCaseService struct {
	CasesRepository    *casesRepository.CasesRepository
	ChildrenRepository *childrenRepository.ChildrenRepository
	MomRepository      *momRepository.MomRepository
}

func NewUpdateCaseService(
	casesRepository *casesRepository.CasesRepository,
	childrenRepository *childrenRepository.ChildrenRepository,
	momRepository *momRepository.MomRepository,
) *UpdateCaseService {
	return &UpdateCaseService{
		CasesRepository:    casesRepository,
		ChildrenRepository: childrenRepository,
		MomRepository:      momRepository,
	}
}
