package children

import (
	service "new-born-baby-backend/core/children/command/create"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *ChildrenController) Create(c ctx.Context) (responseapi.Result, error) {
	request := new(service.RequestModel)
	result := responseapi.Result{}

	if err := c.BodyParser(request); err != nil {
		result.SetBadRequest("Invalid Data format", "รูปเเบบของข้อมูลไม่ถูกต้อง")
		return result, err
	}

	return sv.ChildrenService.CreateService.Handler(c, *request)
}
