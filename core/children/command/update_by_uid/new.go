package update_by_uid

import (
	ChilderRepository "new-born-baby-backend/integration/repository/children"
)

type UpdateByUidService struct {
	ChilderRepository *ChilderRepository.ChildrenRepository
}

func NewUpdateByUidService(
	ChilderRepository *ChilderRepository.ChildrenRepository,
) *UpdateByUidService {
	return &UpdateByUidService{
		ChilderRepository: ChilderRepository,
	}
}
