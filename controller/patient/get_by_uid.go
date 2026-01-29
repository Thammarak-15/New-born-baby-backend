package patient

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api" // เพิ่ม import นี้
)

func (sv *PatientController) GetByUid(c ctx.Context) (responseapi.Result, error) {
	uid := c.Params("uid")

	result, err := sv.PatientService.GetByUidService.Handler(c, uid)

	return result, err
}
