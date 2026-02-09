package member

import (
	service "new-born-baby-backend/core/member/command/create"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *MemberController) Create(c ctx.Context) (responseApi.Result, error) {
	result := responseApi.Result{}

	request := new(service.RequestModel)
	if err := c.BodyParser(request); err != nil {
		result.SetBadRequest("Invalid Data format", "รูปเเบบของข้อมูลไม่ถูกต้อง")
		return result, err
	}

	return sv.MemberService.CreateService.Handler(c, *request)
}
