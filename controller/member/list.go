package member

import (
	service "new-born-baby-backend/core/member/query/list"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *MemberController) List(c ctx.Context) (responseApi.Result, error) {
	limit := c.Query("limit")
	page := c.Query("page")
	search := c.Query("search")
	username := c.Query("username")
	firstName := c.Query("first_name")
	lastName := c.Query("last_name")
	email := c.Query("email")
	phone := c.Query("phone")
	roleId := c.Query("role_id")
	isActive := c.Query("is_active")

	request := service.RequestModel{
		Search:    search,
		Username:  username,
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Phone:     phone,
		RoleId:    roleId,
		IsActive:  isActive,
	}

	return sv.MemberService.ListService.Handler(c, request, limit, page)
}
