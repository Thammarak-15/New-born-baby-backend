package role

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *RoleController) GetByRoleId(c ctx.Context) (responseApi.Result, error) {
	roleId := c.Params("role_id")

	return sv.RoleService.GetByRoleIdService.Handler(c, roleId)
}
