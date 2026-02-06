package create

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	childerRepository "new-born-baby-backend/integration/repository/children"
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type CreateService struct {
	ChilderRepository *childerRepository.ChildrenRepository
	MomRepository     *momRepository.MomRepository
	CasesRepository   *casesRepository.CasesRepository
}

func NewCreateService(
	childerRepository *childerRepository.ChildrenRepository,
	momRepository *momRepository.MomRepository,
	casesRepository *casesRepository.CasesRepository,
) *CreateService {
	return &CreateService{
		ChilderRepository: childerRepository,
		MomRepository:     momRepository,
		CasesRepository:   casesRepository,
	}
}
