package cases

import (
	"new-born-baby-backend/core/cases/command/create"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *CasesController) Create(c ctx.Context) (responseApi.Result, error) {
	result := responseApi.Result{}

	request := new(create.RequestModel)
	if err := c.BodyParser(request); err != nil {
		result.SetBadRequest("Invalid Data format", "รูปเเบบของข้อมูลไม่ถูกต้อง")
		return result, err
	}

	return sv.CasesService.CreateService.Handler(c, *request)
}
