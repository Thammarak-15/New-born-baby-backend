package create

import (
	roleRepository "new-born-baby-backend/integration/repository/role"
)

type CreateService struct {
	RoleRepository *roleRepository.RoleRepository
}

func NewCreateService(
	roleRepository *roleRepository.RoleRepository,
) *CreateService {
	return &CreateService{
		RoleRepository: roleRepository,
	}
}
