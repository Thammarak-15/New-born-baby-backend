package patient

import (
	"new-born-baby-backend/core/patient/command/create"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *PatientController) Create(c ctx.Context) (responseapi.Result, error) {
	request := new(create.RequestModel) // create ตรงนี้จะอ้างอิงจาก package name ของไฟล์ใน core/...
	if err := c.BodyParser(request); err != nil {
		return responseapi.Result{}, err
	}

	return sv.PatientService.CreateService.Handler(c, *request)
}
