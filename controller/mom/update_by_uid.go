package mom

import (
	service "new-born-baby-backend/core/mom/command/update_by_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *MomController) Update(c ctx.Context) (responseapi.Result, error) {
	uid := c.Params("uid")
	request := new(service.RequestModel)
	result := responseapi.Result{}

	if err := c.BodyParser(request); err != nil {
		result.SetBadRequest("Invalid Data format", "รูปเเบบของข้อมูลไม่ถูกต้อง")
		return result, err
	}

	return sv.MomService.UpdateByUidService.Handler(c, uid, *request)
}
