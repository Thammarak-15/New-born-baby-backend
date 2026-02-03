package list

import (
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type ListService struct {
	MomRepository *momRepository.MomRepository
}

func NewListService(
	momRepository *momRepository.MomRepository,
) *ListService {
	return &ListService{
		MomRepository: momRepository,
	}
}
