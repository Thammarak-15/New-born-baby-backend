package mom

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *MomController) DeleteByUid(c ctx.Context) (responseApi.Result, error) {
	uid := c.Params("uid")

	return sv.MomService.DeleteByUidService.Handler(c, uid)
}
