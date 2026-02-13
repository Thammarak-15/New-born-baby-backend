package update_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	"time"
)

func (service *UpdateByUidService) Handler(c ctx.Context, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	checkChildren, _ := service.ChilderRepository.GetByUid(request.Uid)
	if checkChildren == nil {
		result.SetNotFound("Children")
		return result, nil
	}

	dotTime, err := time.Parse("2006-01-02 15:04", request.DOT)
	if err != nil {
		result.SetBadRequest("Invalid format date", "Invalid format date")
		return result, nil
	}

	updateData := map[string]interface{}{}
	updateData["first_name"] = request.FirstName
	updateData["last_name"] = request.LastName
	updateData["hn"] = request.Hn
	updateData["weight"] = request.Weight
	updateData["height"] = request.Height
	updateData["sex"] = request.Sex
	updateData["dot"] = dotTime
	updateData["dot_Str"] = dotTime.Format("2006-01-02 15:04")

	if err := service.ChilderRepository.UpdateByUid(request.Uid, updateData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getDetail, err := service.ChilderRepository.GetByUid(request.Uid)
	if err != nil {
		result.SetNotFound("Children")
		return result, nil
	}

	resultData := ResultModel{
		Uid:          getDetail.Uid.String(),
		CasesUid:     getDetail.CasesUid.String(),
		MomUid:       getDetail.MomUid.String(),
		FirstName:    getDetail.FirstName,
		LastName:     getDetail.LastName,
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
