package create

import (
	childerRepository "new-born-baby-backend/integration/repository/children"
	MomRepository "new-born-baby-backend/integration/repository/mom"
)

type CreateService struct {
	ChilderRepository *childerRepository.ChildrenRepository
	MomRepository     *MomRepository.MomRepository
}

func NewCreateService(
	childerRepository *childerRepository.ChildrenRepository,
	momRepository *MomRepository.MomRepository,
) *CreateService {
	return &CreateService{
		ChilderRepository: childerRepository,
		MomRepository:     momRepository,
	}
}
