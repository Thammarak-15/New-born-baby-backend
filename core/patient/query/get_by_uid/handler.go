package get_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *GetByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}

	getPatient, err := service.MomRepository.GetByUid(uid)
	if err != nil {
		return result, err
	}

	if getPatient == nil {
		result.SetNotFound("Patient not found")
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
