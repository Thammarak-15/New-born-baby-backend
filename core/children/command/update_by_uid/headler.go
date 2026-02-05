package update_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *UpdateByUidService) Handler(c ctx.Context, uid string, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	checkchildren, _ := service.ChilderRepository.GetByUid(request.Hn)
	if checkchildren == nil {
		result.SetNotFound("Hn")
		return result, nil
	}

	setData, err := Validate(request)
	if err != nil {
		result.SetBadRequest(err.Error(), err.Error())
		return result, nil
	}

	if err := service.ChilderRepository.UpdateByUid(request.Hn, setData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getDetail, _ := service.ChilderRepository.GetByUid(request.Hn)

	resultData := ResultModel{
		Firstname:    getDetail.Firstname,
		Lastname:     getDetail.Lastname,
		Hn:           getDetail.Hn,
		DOTStr:       getDetail.DOTStr,
		Weight:       getDetail.Weight,
		Height:       getDetail.Height,
		Sex:          getDetail.Sex,
		UpdatedAt:    &getDetail.UpdatedAt,
		UpdatedAtStr: getDetail.UpdatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)
	return result, nil

}
