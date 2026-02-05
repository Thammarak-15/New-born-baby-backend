package get_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *GetByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}

	getDetail, _ := service.MomRepository.GetByUid(uid)
	if getDetail == nil {
		result.SetNotFound("Mom")
		return result, nil
	}

	resultData := ResultModel{
		Uid:          getDetail.Uid.String(),
		Hn:           getDetail.Hn,
		NationalId:   getDetail.NationalId,
		Firstname:    getDetail.Firstname,
		Lastname:     getDetail.Lastname,
		MobilePhone:  getDetail.MobilePhone,
		Email:        getDetail.Email,
		CreatedAt:    &getDetail.CreatedAt,
		CreatedAtStr: getDetail.CreatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)

	return result, nil
}
