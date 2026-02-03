package update

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	"time"
)

func (service *UpdateCaseService) Handler(c ctx.Context, uid string, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	getCase, err := service.CasesRepo.GetByUid(uid)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}
	if getCase == nil {
		result.SetNotFound("Case")
		return result, nil
	}

	if request.DOTBabyStr != "" {
		dotBaby, err := time.Parse("2006-01-02", request.DOTBabyStr)
		if err != nil {
			result.SetBadRequest("dot_baby_str", "รูปแบบวันที่ไม่ถูกต้อง (YYYY-MM-DD)")
			return result, err
		}
		getCase.DOTBaby = &dotBaby
	}

	getCase.Status = request.Status
	getCase.StatusDesc = request.StatusDesc

	if err := service.CasesRepo.Update(getCase); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	result.SetOK(nil)
	return result, nil
}
