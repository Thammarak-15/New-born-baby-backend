package get_by_uid

import (
	roleRepository "new-born-baby-backend/integration/repository/role"
)

type GetByUidService struct {
	RoleRepository *roleRepository.RoleRepository
}

func NewGetByUidService(
	roleRepository *roleRepository.RoleRepository,
) *GetByUidService {
	return &GetByUidService{
		RoleRepository: roleRepository,
	}
}
