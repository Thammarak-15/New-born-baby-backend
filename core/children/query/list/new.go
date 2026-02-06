package list

import (
	childrenRepository "new-born-baby-backend/integration/repository/children"
)

type ListService struct {
	ChildrenRepository *childrenRepository.ChildrenRepository
}

func NewListService(
	childrenRepository *childrenRepository.ChildrenRepository,
) *ListService {
	return &ListService{
		ChildrenRepository: childrenRepository,
	}
}
