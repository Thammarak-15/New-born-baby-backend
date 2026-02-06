package children

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *ChildrenController) GetByUid(c ctx.Context) (responseapi.Result, error) {
	uid := c.Params("uid")

	result, err := sv.ChildrenService.GetByUidService.Handler(c, uid)

	return result, err
}
