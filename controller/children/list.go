package children

import (
	list "new-born-baby-backend/core/children/query/list"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *ChildrenController) List(c ctx.Context) (responseApi.Result, error) {
	limit := c.Query("limit")
	page := c.Query("page")

	request := list.RequestModel{}
	return sv.ChildrenService.ListService.Handler(c, request, limit, page)
}
