package get_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *GetByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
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

	resultData := ResultModel{
		Uid:          getCase.Uid.String(),
		PatientUid:   getCase.PatientUid.String(),
		DOTBaby:      getCase.DOTBaby,
		DOTBabyStr:   getCase.DOTBaby.Format("2006-01-02"),
		Status:       getCase.Status,
		StatusDesc:   getCase.StatusDesc,
		CreatedAt:    &getCase.CreatedAt,
		CreatedAtStr: getCase.CreatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)
	return result, nil
}
