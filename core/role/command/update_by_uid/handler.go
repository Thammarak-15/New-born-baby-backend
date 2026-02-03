package update

import (
	// configEnv "new-born-baby-backend/config/env"
	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *UpdateByUidService) Handler(c ctx.Context, uid string, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	checkRole, _ := service.RoleRepository.GetByUid(uid)
	if checkRole == nil {
		result.SetNotFound("Role")
		return result, fmt.Errorf("Not Found Role")
	}

	checkDupRoleName, _ := service.RoleRepository.GetCheckRoleName(checkRole.Uid.String(), request.Name)
	if checkDupRoleName != nil {
		result.SetRequestAlreadyExist("Role")
		return result, fmt.Errorf("Role Is Already")
	}

	updateData := map[string]interface{}{
		"name": request.Name,
	}

	if err := service.RoleRepository.UpdateByUid(checkRole.Uid.String(), updateData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	resultData := ResultModel{
		Uid:    checkRole.Uid.String(),
		Name:   request.Name,
		RoleId: checkRole.RoleId,
	}

	result.SetOK(resultData)
	return result, nil
}
