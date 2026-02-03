package role

import (
	"fmt"
	service "new-born-baby-backend/core/role/command/create"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *RoleController) Create(c ctx.Context) (responseApi.Result, error) {
	request := new(service.RequestModel)
	if err := c.BodyParser(request); err != nil {
		fmt.Println(err)
	}

	return sv.RoleService.CreateService.Handler(c, *request)
}
