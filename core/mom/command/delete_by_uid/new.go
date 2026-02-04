package delete_by_uid

import (
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type DeleteByUidService struct {
	MomRepository *momRepository.MomRepository
}

func NewDeleteByUidService(
	momRepository *momRepository.MomRepository,
) *DeleteByUidService {
	return &DeleteByUidService{
		MomRepository: momRepository,
	}
}
