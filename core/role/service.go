package role

import (
	createService "new-born-baby-backend/core/role/command/create"
	deleteByUidService "new-born-baby-backend/core/role/command/delete_by_uid"
	updateByUidService "new-born-baby-backend/core/role/command/update_by_uid"
	getByRoleIdService "new-born-baby-backend/core/role/query/get_by_role_id"
	getByUidService "new-born-baby-backend/core/role/query/get_by_uid"
	listService "new-born-baby-backend/core/role/query/list"
)

type RoleService struct {
	CreateService      *createService.CreateService
	UpdateByUidService *updateByUidService.UpdateByUidService
	DeleteByUidService *deleteByUidService.DeleteByUidService
	GetByRoleIdService *getByRoleIdService.GetByRoleIdService
	GetByUidService    *getByUidService.GetByUidService
	ListService        *listService.ListService
}

func NewRoleService(
	createService *createService.CreateService,
	updateByUidService *updateByUidService.UpdateByUidService,
	deleteByUidService *deleteByUidService.DeleteByUidService,
	getByRoleIdService *getByRoleIdService.GetByRoleIdService,
	getByUidService *getByUidService.GetByUidService,
	listService *listService.ListService,
) *RoleService {
	return &RoleService{
		CreateService:      createService,
		UpdateByUidService: updateByUidService,
		DeleteByUidService: deleteByUidService,
		GetByRoleIdService: getByRoleIdService,
		GetByUidService:    getByUidService,
		ListService:        listService,
	}
}
