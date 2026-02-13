package cases

import (
	list "new-born-baby-backend/core/cases/query/list"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *CasesController) List(c ctx.Context) (responseApi.Result, error) {
	limit := c.Query("limit")
	page := c.Query("page")
	search := c.Query("search")
	status := c.Query("status")
	sortBy := c.Query("sort_by")
	orderBy := c.Query("order_by")

	request := list.RequestModel{
		Search:  search,
		Status:  status,
		SortBy:  sortBy,
		OrderBy: orderBy,
	}
	return sv.CasesService.ListService.Handler(c, request, limit, page)
}
