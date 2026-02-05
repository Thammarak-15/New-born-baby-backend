package children

import (
	update "new-born-baby-backend/core/children/command/update_by_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *ChildrenController) Update(c ctx.Context) (responseapi.Result, error) {
	uid := c.Params("uid")
	request := new(update.RequestModel)

	if err := c.BodyParser(request); err != nil {
		return responseapi.Result{}, err
	}

	return sv.ChildrenService.UpdateByUidService.Handler(c, uid, *request)
}
