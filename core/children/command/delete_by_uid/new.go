package delete_by_uid

import (
	ChilderRepository "new-born-baby-backend/integration/repository/children"
)

type DeleteByUidService struct {
	ChilderRepository *ChilderRepository.ChildrenRepository
}

func NewUpdateByUidService(
	ChilderRepository *ChilderRepository.ChildrenRepository,
) *DeleteByUidService {
	return &DeleteByUidService{
		ChilderRepository: ChilderRepository,
	}
}
