package patient

import (
	update "new-born-baby-backend/core/patient/command/update_by_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *PatientController) Update(c ctx.Context) (responseapi.Result, error) {
	uid := c.Params("uid")

	request := new(update.RequestModel)
	if err := c.BodyParser(request); err != nil {
		return responseapi.Result{}, err
	}

	return sv.PatientService.UpdateByUidService.Handler(c, uid, *request)
}
