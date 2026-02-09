package cases

import (
	update "new-born-baby-backend/core/cases/command/update_by_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *CasesController) Update(c ctx.Context) (responseApi.Result, error) {
	uid := c.Params("uid")
	result := responseApi.Result{}

	request := new(update.RequestModel)
	if err := c.BodyParser(request); err != nil {
		result.SetBadRequest("Invalid Data format", "รูปเเบบของข้อมูลไม่ถูกต้อง")
		return result, err
	}

	return sv.CasesService.UpdateByUidService.Handler(c, uid, *request)
}
