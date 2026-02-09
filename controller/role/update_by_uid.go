package role

import (
	service "new-born-baby-backend/core/role/command/update_by_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *RoleController) UpdateByUid(c ctx.Context) (responseApi.Result, error) {
	uid := c.Params("uid")
	result := responseApi.Result{}

	request := new(service.RequestModel)
	if err := c.BodyParser(request); err != nil {
		result.SetBadRequest("Invalid Data format", "รูปเเบบของข้อมูลไม่ถูกต้อง")
		return result, err
	}

	return sv.RoleService.UpdateByUidService.Handler(c, uid, *request)
}
