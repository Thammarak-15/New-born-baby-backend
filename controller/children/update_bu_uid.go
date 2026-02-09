package children

import (
	update "new-born-baby-backend/core/children/command/update_by_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *ChildrenController) Update(c ctx.Context) (responseApi.Result, error) {
	uid := c.Params("uid")
	result := responseApi.Result{}

	request := new(update.RequestModel)
	if err := c.BodyParser(request); err != nil {
		result.SetBadRequest("Invalid Data format", "รูปเเบบของข้อมูลไม่ถูกต้อง")
		return result, err
	}

	request.Uid = uid

	return sv.ChildrenService.UpdateByUidService.Handler(c, *request)
}
