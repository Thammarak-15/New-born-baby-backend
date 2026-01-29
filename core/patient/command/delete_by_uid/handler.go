package delete_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *DeleteByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}
	getPatient, _ := service.PatientRepository.GetByUid(uid)
	if getPatient == nil {
		result.SetNotFound("Patient")

		return result, nil
	}

	if err := service.PatientRepository.DeleteByUid(uid); err != nil {
		result.SetInternalServerError()
		return result, err
	}
	result.SetOK(nil)
	return result, nil
}
