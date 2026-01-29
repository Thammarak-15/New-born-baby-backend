package update_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *UpdateByUidService) Handler(c ctx.Context, uid string, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	checkPatient, _ := service.PatientRepo.GetByUid(uid)
	if checkPatient == nil {
		result.SetNotFound("Patient not found")
		return result, nil
	}

	if request.NationalId != "" && request.NationalId != checkPatient.NationalId {
		duplicate, _ := service.PatientRepo.GetCheckNationalIdDuplicate(uid, request.NationalId)
		if duplicate != nil {
			result.SetRequestAlreadyExist("National ID already exists")
			return result, nil
		}
	}

	setData, err := Validate(request)
	if err != nil {
		result.SetBadRequest(err.Error(), err.Error())
		return result, nil
	}

	if err := service.PatientRepo.UpdateByUid(uid, setData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	updatedPatient, _ := service.PatientRepo.GetByUid(uid)

	resultData := ResultModel{
		Hn:           updatedPatient.Hn,
		NationalId:   updatedPatient.NationalId,
		Firstname:    updatedPatient.Firstname,
		Lastname:     updatedPatient.Lastname,
		MobilePhone:  updatedPatient.MobilePhone,
		Email:        updatedPatient.Email,
		CreatedAt:    &updatedPatient.CreatedAt,
		CreatedAtStr: updatedPatient.CreatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)

	return result, nil
}
