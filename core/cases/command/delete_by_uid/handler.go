package delete_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *DeleteCaseService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}

	getCase, _ := service.CasesRepository.GetByUid(uid)
	if getCase == nil {
		result.SetNotFound("Case")
		return result, nil
	}

	if err := service.CasesRepository.DeleteByUid(getCase.Uid.String()); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	if err := service.ChildrenRepository.DeleteByOtherUid("", getCase.Uid.String(), ""); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	result.SetOK(nil)
	return result, nil
}
