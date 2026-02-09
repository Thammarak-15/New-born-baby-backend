package cases

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *CasesController) DeleteByUid(c ctx.Context) (responseApi.Result, error) {
	uid := c.Params("uid")

	return sv.CasesService.DeleteByUidService.Handler(c, uid)
}
