package update_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	"time"
)

func (service *UpdateByUidService) Handler(c ctx.Context, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	checkchildren, _ := service.ChilderRepository.GetByUid(request.Uid)
	if checkchildren == nil {
		result.SetNotFound("Child UID")
		return result, nil
	}

	dotTime, err := time.Parse("2006-01-02 15:04", request.DOT)

	val := map[string]interface{}{}

	val["firstname"] = request.Firstname
	val["lastname"] = request.Lastname
	val["hn"] = request.Hn
	val["weight"] = request.Weight
	val["height"] = request.Height
	val["sex"] = request.Sex
	val["dot"] = dotTime
	val["dot_Str"] = dotTime.Format("2006-01-02 15:04")

	if err := service.ChilderRepository.UpdateByUid(request.Uid, val); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getDetail, err := service.ChilderRepository.GetByUid(request.Uid)
	if err != nil {
		return responseApi.Result{}, err
	}

	resultData := ResultModel{

		Uid:          getDetail.Uid.String(),
		CasesUid:     getDetail.CasesUid.String(),
		MomUid:       getDetail.MomUid.String(),
		Firstname:    getDetail.Firstname,
		Lastname:     getDetail.Lastname,
		Hn:           getDetail.Hn,
		DOTStr:       getDetail.DOT.Format("2006-01-02 15:04"),
		Weight:       getDetail.Weight,
		Height:       getDetail.Height,
		Sex:          getDetail.Sex,
		UpdatedAt:    &getDetail.UpdatedAt,
		UpdatedAtStr: getDetail.UpdatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)
	return result, nil

}
