package mom

import (
	service "new-born-baby-backend/core/mom/query/list"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *MomController) List(c ctx.Context) (responseApi.Result, error) {
	limit := c.Query("limit")
	page := c.Query("page")
	search := c.Query("search")

	request := service.RequestModel{
		Search: search,
	}

	return sv.MomService.ListService.Handler(c, request, limit, page)
}
