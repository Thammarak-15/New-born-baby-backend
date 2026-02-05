package create

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
	"strconv"
	"time"

	uuid "github.com/satori/go.uuid"
)

func (service *CreateService) Handler(c ctx.Context, request RequestModel) (responseapi.Result, error) {
	result := responseapi.Result{}

	parsedMomUid, err := uuid.FromString(request.MomUid)
	if err != nil {
		result.SetBadRequest("mom_uid", "Invalid UID format")
		return result, nil
	}

	checkChilder, _ := service.ChilderRepository.GetByUid(request.Hn)
	if checkChilder != nil {
		result.SetRequestAlreadyExist("Hn (Child UID) already exists")
		return result, nil
	}

	DOTStr, err := time.Parse("2006-01-02", request.DOTStr)
	if err != nil {
		result.SetBadRequest("dot_str", "Invalid date format (YYYY-MM-DD)")
		return result, nil
	}

	weight, _ := strconv.ParseFloat(request.Weight, 64)
	height, _ := strconv.ParseFloat(request.Height, 64)

	createData := models.Children{
		MomUid:    &parsedMomUid,
		Firstname: request.Firstname,
		Lastname:  request.Lastname,
		Hn:        request.Hn,
		DOT:       &DOTStr,
		Weight:    weight,
		Height:    height,
		Sex:       request.Sex,
	}

	if err := service.ChilderRepository.Create(&createData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getChildren, _ := service.ChilderRepository.GetByUid(createData.Hn)
	if getChildren == nil {
		result.SetInternalServerError()
		return result, nil
	}

	resultData := ResultModel{
		Firstname:    getChildren.Firstname,
		Lastname:     getChildren.Lastname,
		Hn:           getChildren.Hn,
		DOTStr:       getChildren.DOTStr,
		Weight:       getChildren.Weight,
		Height:       getChildren.Height,
		Sex:          getChildren.Sex,
		CreatedAt:    &getChildren.CreatedAt,
		CreatedAtStr: getChildren.CreatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)
	return result, nil

}
