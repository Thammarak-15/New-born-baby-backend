package list

import (
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type ListService struct {
	MomPepo *momRepository.MomRepository
}

func NewListService(
	momRepository *momRepository.MomRepository,
) *ListService {
	return &ListService{
		MomPepo: momRepository,
	}
}
