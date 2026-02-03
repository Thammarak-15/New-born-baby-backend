package list

import (
	roleRepository "new-born-baby-backend/integration/repository/role"
)

type ListService struct {
	RoleRepository *roleRepository.RoleRepository
}

func NewListService(
	roleRepository *roleRepository.RoleRepository,
) *ListService {
	return &ListService{
		RoleRepository: roleRepository,
	}
}
