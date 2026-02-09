package get_by_uid

import (
	ChilderRepository "new-born-baby-backend/integration/repository/children"
)

type GetByUidService struct {
	ChilderRepository *ChilderRepository.ChildrenRepository
}

func NewGetByUidService(
	ChilderRepository *ChilderRepository.ChildrenRepository,
) *GetByUidService {
	return &GetByUidService{
		ChilderRepository: ChilderRepository,
	}
}
