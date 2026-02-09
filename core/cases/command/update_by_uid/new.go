package update

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	childrenRepository "new-born-baby-backend/integration/repository/children"
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type UpdateByUidService struct {
	CasesRepository    *casesRepository.CasesRepository
	ChildrenRepository *childrenRepository.ChildrenRepository
	MomRepository      *momRepository.MomRepository
}

func NewUpdateByUidService(
	casesRepository *casesRepository.CasesRepository,
	childrenRepository *childrenRepository.ChildrenRepository,
	momRepository *momRepository.MomRepository,
) *UpdateByUidService {
	return &UpdateByUidService{
		CasesRepository:    casesRepository,
		ChildrenRepository: childrenRepository,
		MomRepository:      momRepository,
	}
}
