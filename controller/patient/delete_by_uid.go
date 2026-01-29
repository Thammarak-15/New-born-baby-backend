package patient

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *PatientController) DeleteByUid(c ctx.Context) (responseapi.Result, error) {
	uid := c.Params("uid")

	// ✅ เรียก Service และ return ค่าทอดต่อออกไปทันที
	return sv.PatientService.DeleteByUidService.Handler(c, uid)
}
