package mom

import (
	service "new-born-baby-backend/core/mom/command/create"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *MomController) Create(c ctx.Context) (responseapi.Result, error) {
	request := new(service.RequestModel) // create ตรงนี้จะอ้างอิงจาก package name ของไฟล์ใน core/...
	result := responseapi.Result{}

	if err := c.BodyParser(request); err != nil {
		result.SetBadRequest("Invalid Data format", "รูปเเบบของข้อมูลไม่ถูกต้อง")
		return result, err
	}

	return sv.MomService.CreateService.Handler(c, *request)
}
