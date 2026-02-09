package delete_by_uid

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *DeleteByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}
	getMom, _ := service.MomRepository.GetByUid(uid)
	if getMom == nil {
		result.SetNotFound("Uid mom id not found")
		return result, nil
	}

	if err := service.MomRepository.DeleteByUid(uid); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	result.SetOK(nil)
	return result, nil
}
