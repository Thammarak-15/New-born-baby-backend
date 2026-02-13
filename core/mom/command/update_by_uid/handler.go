package update_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *UpdateByUidService) Handler(c ctx.Context, uid string, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	checkMom, _ := service.MomRepository.GetByUid(uid)
	if checkMom == nil {
		result.SetNotFound("Uid mom is not found")
		return result, nil
	}

	if request.NationalId != "" && request.NationalId != checkMom.NationalId {
		duplicate, _ := service.MomRepository.GetCheckNationalIdDuplicate(uid, request.NationalId)
		if duplicate != nil {
			result.SetRequestAlreadyExist("National ID")
			return result, nil
		}
	}

	setData, err := Validate(request)
	if err != nil {
		result.SetBadRequest(err.Error(), err.Error())
		return result, nil
	}

	if err := service.MomRepository.UpdateByUid(uid, setData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getDetail, _ := service.MomRepository.GetByUid(uid)

	resultData := ResultModel{
		Uid:          getDetail.Uid.String(),
		Hn:           getDetail.Hn,
		NationalId:   getDetail.NationalId,
		FirstName:    getDetail.FirstName,
		LastName:     getDetail.LastName,
		MobilePhone:  getDetail.MobilePhone,
		Email:        getDetail.Email,
		UpdatedAt:    &getDetail.UpdatedAt,
		UpdatedAtStr: getDetail.UpdatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)
	return result, nil
}
