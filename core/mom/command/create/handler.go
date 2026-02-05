package create

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
)

func (service *CreateService) Handler(c ctx.Context, request RequestModel) (responseapi.Result, error) {
	result := responseapi.Result{}

	checkMom, _ := service.MomRepository.GetByNationalId(request.NationalId)
	if checkMom != nil {
		result.SetRequestAlreadyExist("National ID")
		return result, nil
	}

	createData := models.Mom{
		Hn:          request.Hn,
		NationalId:  request.NationalId,
		Firstname:   request.Firstname,
		Lastname:    request.Lastname,
		MobilePhone: request.MobilePhone,
		Email:       request.Email,
	}

	if err := service.MomRepository.Create(&createData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getMom, _ := service.MomRepository.GetByNationalId(createData.NationalId)
	if getMom == nil {
		result.SetInternalServerError()
		return result, nil
	}

	resultData := ResultModel{
		Uid:          getMom.Uid.String(),
		Hn:           getMom.Hn,
		NationalId:   getMom.NationalId,
		Firstname:    getMom.Firstname,
		Lastname:     getMom.Lastname,
		MobilePhone:  getMom.MobilePhone,
		Email:        getMom.Email,
		CreatedAt:    &getMom.CreatedAt,
		CreatedAtStr: getMom.CreatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)
	return result, nil
}
