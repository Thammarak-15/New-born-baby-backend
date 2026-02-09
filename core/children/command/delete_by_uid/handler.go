package delete_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *DeleteByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}

	getChildren, _ := service.ChilderRepository.GetByUid(uid)
	if getChildren == nil {
		result.SetNotFound("Not Found UID")
		return result, nil
	}

	if err := service.ChilderRepository.DeleteByOtherUid(uid, "", ""); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	result.SetOK(nil)
	return result, nil
}
