package role

import (
	"fmt"
	service "new-born-baby-backend/core/role/command/update_by_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *RoleController) UpdateByUid(c ctx.Context) (responseApi.Result, error) {
	uid := c.Params("uid")

	request := new(service.RequestModel)
	if err := c.BodyParser(request); err != nil {
		fmt.Println(err)
	}

	return sv.RoleService.UpdateByUidService.Handler(c, uid, *request)
}
