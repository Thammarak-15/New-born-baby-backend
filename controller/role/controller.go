package role

import (
	roleService "new-born-baby-backend/core/role"
)

type RoleController struct {
	RoleService *roleService.RoleService
}

func NewRoleController(
	roleService *roleService.RoleService,
) *RoleController {
	return &RoleController{
		RoleService: roleService,
	}
}
