package mom

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *MomController) DeleteByUid(c ctx.Context) (responseapi.Result, error) {
	uid := c.Params("uid")

	return sv.MomService.DeleteByUidService.Handler(c, uid)
}
