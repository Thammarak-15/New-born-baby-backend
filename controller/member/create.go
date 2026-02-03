package member

import (
	"fmt"
	service "new-born-baby-backend/core/member/command/create"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *MemberController) Create(c ctx.Context) (responseApi.Result, error) {
	request := new(service.RequestModel)
	if err := c.BodyParser(request); err != nil {
		fmt.Println(err)
	}

	return sv.MemberService.CreateService.Handler(c, *request)
}
