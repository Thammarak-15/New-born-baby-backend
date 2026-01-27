package delete_by_uid

import (
	// configEnv "new-born-baby-backend/config/env"

	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *DeleteByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}

	checkRole, _ := service.RoleRepository.GetByUid(uid)
	if checkRole == nil {
		result.SetNotFound("Role")
		return result, fmt.Errorf("Not Found Role")
	}

	if err := service.RoleRepository.DeleteByUid(checkRole.Uid.String()); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	result.SetOK(nil)
	return result, nil
}
