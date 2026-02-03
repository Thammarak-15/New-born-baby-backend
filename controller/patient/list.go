package patient

import (
	list "new-born-baby-backend/core/patient/query/list"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *PatientController) List(c ctx.Context) (responseapi.Result, error) {
	limit := c.Query("limit")
	page := c.Query("page")
	search := c.Query("search")

	request := list.RequestModel{
		Search: search,
	}

	return sv.PatientService.ListService.Handler(c, request, limit, page)
}
