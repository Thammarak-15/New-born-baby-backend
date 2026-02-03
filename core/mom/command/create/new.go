package create

import (
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type CreateService struct {
	MomRepository *momRepository.MomRepository
}

func NewCreateService(
	momRepository *momRepository.MomRepository,
) *CreateService {
	return &CreateService{
		MomRepository: momRepository,
	}
}
