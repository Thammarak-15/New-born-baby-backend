package update

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *UpdateCaseService) Handler(c ctx.Context, uid string, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	getCase, err := service.CasesRepository.GetByUid(uid)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}
	if getCase == nil {
		result.SetNotFound("Case is not found")
		return result, nil
	}

	getCase.Status = request.Status
	getCase.StatusDesc = request.StatusDesc

	if err := service.CasesRepository.Update(getCase); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	UpdateCase, _ := service.CasesRepository.GetByUid(uid)

	resultdata := ResultModel{
		Uid:          UpdateCase.Uid.String(),
		MomUid:       UpdateCase.MomUid.String(),
		DOTBabyStr:   UpdateCase.DOTBaby.Format("2006-01-02"),
		Status:       UpdateCase.Status,
		StatusDesc:   UpdateCase.StatusDesc,
		UpdatedAt:    &UpdateCase.UpdatedAt,
		UpdatedAtStr: UpdateCase.UpdatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultdata)
	return result, nil
}
