package create

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
)

func (service *CreatePatientService) Handler(c ctx.Context, request RequestModel) (responseapi.Result, error) {
	result := responseapi.Result{}

	checkPatient, _ := service.PatientRepo.GetByNationalId(request.NationalId)
	if checkPatient != nil {
		result.SetRequestAlreadyExist("National ID")
		return result, nil
	}

	createData := models.Patient{
		Hn:          request.Hn,
		NationalId:  request.NationalId,
		Firstname:   request.Firstname,
		Lastname:    request.Lastname,
		MobilePhone: request.MobilePhone,
		Email:       request.Email,
	}

	if err := service.PatientRepo.Create(&createData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getPatient, _ := service.PatientRepo.GetByNationalId(createData.NationalId)

	if getPatient == nil {
		result.SetInternalServerError()
		return result, nil
	}

	resultData := ResultModel{
		Hn:           getPatient.Hn,
		NationalId:   getPatient.NationalId,
		Firstname:    getPatient.Firstname,
		Lastname:     getPatient.Lastname,
		MobilePhone:  getPatient.MobilePhone,
		Email:        getPatient.Email,
		CreatedAt:    &getPatient.CreatedAt,
		CreatedAtStr: getPatient.CreatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)
	return result, nil
}
