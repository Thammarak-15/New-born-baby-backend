package cases

import (
	"new-born-baby-backend/core/cases/command/create"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *CasesController) Create(c ctx.Context) (responseapi.Result, error) {
	request := new(create.RequestModel)

	if err := c.BodyParser(request); err != nil {
		return responseapi.Result{}, err
	}

	return sv.CasesService.CreateService.Handler(c, *request)
}
