package member

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *MemberController) GetByUid(c ctx.Context) (responseApi.Result, error) {
	uid := c.Params("uid")

	return sv.MemberService.GetByUidService.Handler(c, uid)
}
