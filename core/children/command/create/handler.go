package create

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
	"strconv"
	"time"
)

func (service *CreateService) Handler(c ctx.Context, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	checkHn, err := service.ChilderRepository.GetByHn(request.Hn)
	if checkHn != nil {
		result.SetRequestAlreadyExist("Hn")
		return result, err
	}

	checkMom, err := service.MomRepository.GetByUid(request.MomUid)
	if err != nil || checkMom == nil {
		result.SetNotFound("Not Fround mom_uid")
		return result, err
	}

	checkCase, err := service.CasesRepository.GetByUid(request.CasesUid)
	if err != nil || checkCase == nil {
		result.SetNotFound("Not Fround case_uid")
		return result, err
	}

	weight, _ := strconv.ParseFloat(request.Weight, 64)
	height, _ := strconv.ParseFloat(request.Height, 64)

	dotTime, err := time.Parse("2006-01-02 15:04", request.DOT)

	createData := models.Children{
		CasesUid:  &checkCase.Uid,
		MomUid:    &checkMom.Uid,
		FirstName: request.FirstName,
		LastName:  request.LastName,
		Hn:        request.Hn,
		DOT:       &dotTime,
		DOTStr:    dotTime.Format("2006-01-02 15:04"),
		Weight:    weight,
		Height:    height,
		Sex:       request.Sex,
	}

	if err := service.ChilderRepository.Create(&createData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getChildren, _ := service.ChilderRepository.GetByUid(createData.Uid.String())
	if getChildren == nil {
		result.SetNotFound("Children")
		return result, err
	}

	resultData := ResultModel{
		Uid:          getChildren.Uid.String(),
		CasesUid:     getChildren.CasesUid.String(),
		MomUid:       getChildren.MomUid.String(),
		FirstName:    getChildren.FirstName,
		LastName:     getChildren.LastName,
		Hn:           getChildren.Hn,
		Dot:          getChildren.DOT,
		DOTStr:       getChildren.DOT.Format("2006-01-02 15:04"),
		Weight:       getChildren.Weight,
		Height:       getChildren.Height,
		Sex:          getChildren.Sex,
		CreatedAt:    &getChildren.CreatedAt,
		CreatedAtStr: getChildren.CreatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)
	return result, nil
}
