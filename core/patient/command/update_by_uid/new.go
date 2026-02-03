package update_by_uid

import (
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type UpdateByUidService struct {
	MomRepository momRepository.MomRepository
}

func NewUpdateByUidService(
	momRepository *momRepository.MomRepository,
) *UpdateByUidService {
	return &UpdateByUidService{
		MomRepository: *momRepository,
	}
}
