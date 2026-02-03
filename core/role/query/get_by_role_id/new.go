package get_by_role_id

import (
	roleRepository "new-born-baby-backend/integration/repository/role"
)

type GetByRoleIdService struct {
	RoleRepository *roleRepository.RoleRepository
}

func NewGetByRoleIdService(
	roleRepository *roleRepository.RoleRepository,
) *GetByRoleIdService {
	return &GetByRoleIdService{
		RoleRepository: roleRepository,
	}
}
