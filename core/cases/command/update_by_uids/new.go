package update

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	childrenRepository "new-born-baby-backend/integration/repository/children"
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type UpdateBulkService struct {
	CasesRepository    *casesRepository.CasesRepository
	ChildrenRepository *childrenRepository.ChildrenRepository
	MomRepository      *momRepository.MomRepository
}

func NewUpdateBulkService(
	casesRepository *casesRepository.CasesRepository,
	childrenRepository *childrenRepository.ChildrenRepository,
	momRepository *momRepository.MomRepository,
) *UpdateBulkService {
	return &UpdateBulkService{
		CasesRepository:    casesRepository,
		ChildrenRepository: childrenRepository,
		MomRepository:      momRepository,
	}
}
