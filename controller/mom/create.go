package mom

import (
	service "new-born-baby-backend/core/mom/command/create"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *MomController) Create(c ctx.Context) (responseapi.Result, error) {
	request := new(service.RequestModel) // create ตรงนี้จะอ้างอิงจาก package name ของไฟล์ใน core/...
	if err := c.BodyParser(request); err != nil {
		return responseapi.Result{}, err
	}

	return sv.MomService.CreateService.Handler(c, *request)
}
