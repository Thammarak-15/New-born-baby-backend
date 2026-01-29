package patient

import (
	update "new-born-baby-backend/core/patient/command/update_by_uid"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *PatientController) Update(c ctx.Context) (responseapi.Result, error) {
	// 1. รับ UID จาก Path Parameter (/patient/:uid)
	uid := c.Params("uid")

	// 2. Parse Body เข้า RequestModel
	request := new(update.RequestModel)
	if err := c.BodyParser(request); err != nil {
		return responseapi.Result{}, err
	}

	// 3. เรียก Service โดยส่งทั้ง UID และ Request Data ไป
	// อย่าลืมปรับชื่อฟังก์ชัน Handler ใน Service ให้ return (Result, error) ด้วยนะ
	return sv.PatientService.UpdateByUidService.Handler(c, uid, *request)
}
