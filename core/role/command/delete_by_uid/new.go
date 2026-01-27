package delete_by_uid

import (
	roleRepository "new-born-baby-backend/integration/repository/role"
)

type DeleteByUidService struct {
	RoleRepository *roleRepository.RoleRepository
}

func NewDeleteByUidService(
	roleRepository *roleRepository.RoleRepository,
) *DeleteByUidService {
	return &DeleteByUidService{
		RoleRepository: roleRepository,
	}
}
