package children

import (
	service "new-born-baby-backend/core/children/command/create"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *ChildrenController) Create(c ctx.Context) (responseApi.Result, error) {
	result := responseApi.Result{}

	request := new(service.RequestModel)
	if err := c.BodyParser(request); err != nil {
		result.SetBadRequest("Invalid Data format", "รูปเเบบของข้อมูลไม่ถูกต้อง")
		return result, err
	}

	return sv.ChildrenService.CreateService.Handler(c, *request)
}
