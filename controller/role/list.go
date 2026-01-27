package role

import (
	service "new-born-baby-backend/core/role/query/list"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *RoleController) List(c ctx.Context) (responseApi.Result, error) {
	limit := c.Query("limit")
	page := c.Query("page")
	search := c.Query("search")
	name := c.Query("name")
	roleId := c.Query("role_id")

	request := service.RequestModel{
		Search: search,
		Name:   name,
		RoleId: roleId,
	}

	return sv.RoleService.ListService.Handler(c, request, limit, page)
}
