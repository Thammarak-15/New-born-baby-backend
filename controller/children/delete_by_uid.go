package children

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *ChildrenController) DeleteByUid(c ctx.Context) (responseApi.Result, error) {
	uid := c.Params("uid")

	return sv.ChildrenService.DeleteByUidService.Handler(c, uid)
}
