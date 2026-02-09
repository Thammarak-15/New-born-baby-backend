package update_by_uid

import (
	childerRepository "new-born-baby-backend/integration/repository/children"
)

type UpdateByUidService struct {
	ChilderRepository *childerRepository.ChildrenRepository
}

func NewUpdateByUidService(
	childerRepository *childerRepository.ChildrenRepository,
) *UpdateByUidService {
	return &UpdateByUidService{
		ChilderRepository: childerRepository,
	}
}
