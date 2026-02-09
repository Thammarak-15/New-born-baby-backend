package get_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *GetByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}

	getDetail, _ := service.ChilderRepository.GetByUid(uid)
	if getDetail == nil {
		result.SetNotFound("Children")
		return result, nil
	}

	resultData := ResultModel{
		Uid:       getDetail.Uid.String(),
		CasesUid:  getDetail.CasesUid.String(),
		MomUid:    getDetail.MomUid.String(),
		Firstname: getDetail.Firstname,
		Lastname:  getDetail.Lastname,
		Hn:        getDetail.Hn,
		DOT:       getDetail.DOT,
		DOTStr:    getDetail.DOTStr,
		Weight:    getDetail.Weight,
		Height:    getDetail.Height,
		Sex:       getDetail.Sex,
	}

	result.SetOK(resultData)
	return result, nil
}
