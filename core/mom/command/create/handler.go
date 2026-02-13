package create

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
)

func (service *CreateService) Handler(c ctx.Context, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	checkMom, _ := service.MomRepository.GetByNationalId(request.NationalId)
	if checkMom != nil {
		result.SetRequestAlreadyExist("National ID")
		return result, nil
	}

	createData := models.Mom{
		Hn:          request.Hn,
		NationalId:  request.NationalId,
		FirstName:   request.FirstName,
		LastName:    request.LastName,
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
		FirstName:    getMom.FirstName,
		LastName:     getMom.LastName,
		MobilePhone:  getMom.MobilePhone,
		Email:        getMom.Email,
		CreatedAt:    &getMom.CreatedAt,
		CreatedAtStr: getMom.CreatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)
	return result, nil
}
