package delete_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *DeleteCaseService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}

	getCase, err := service.CasesRepository.GetByUid(uid)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}
	if getCase == nil {
		result.SetNotFound("Case")
		return result, nil
	}

	if err := service.CasesRepository.DeleteByUid(uid); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	result.SetOK(nil)
	return result, nil
}
