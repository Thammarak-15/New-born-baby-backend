package children

import (
	"fmt"
	update "new-born-baby-backend/core/children/command/update_by_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *ChildrenController) Update(c ctx.Context) (responseapi.Result, error) {
	uid := c.Params("uid")
	request := new(update.RequestModel)

	fmt.Printf("uid: %v\n", uid)

	if err := c.BodyParser(request); err != nil {
		return responseapi.Result{}, err
	}

	request.Uid = uid

	fmt.Printf("request: %v\n", request)

	return sv.ChildrenService.UpdateByUidService.Handler(c, *request)
}
