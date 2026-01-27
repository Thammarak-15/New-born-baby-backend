package update

import (
	roleRepository "new-born-baby-backend/integration/repository/role"
)

type UpdateByUidService struct {
	RoleRepository *roleRepository.RoleRepository
}

func NewUpdateByUidService(
	roleRepository *roleRepository.RoleRepository,
) *UpdateByUidService {
	return &UpdateByUidService{
		RoleRepository: roleRepository,
	}
}
