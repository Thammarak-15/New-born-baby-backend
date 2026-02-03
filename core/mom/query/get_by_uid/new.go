package get_by_uid

import (
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type GetByUidService struct {
	MomRepository momRepository.MomRepository
}

func NewGetByUidService(
	momRepository *momRepository.MomRepository,
) *GetByUidService {
	return &GetByUidService{
		MomRepository: *momRepository,
	}
}
