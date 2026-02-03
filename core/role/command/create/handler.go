package create

import (
	// configEnv "new-born-baby-backend/config/env"
	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
	"strconv"
)

func (service *CreateService) Handler(c ctx.Context, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	checkRole, _ := service.RoleRepository.GetByName(request.Name)
	if checkRole != nil {
		result.SetRequestAlreadyExist("Role")
		return result, fmt.Errorf("Role Is Already")
	}

	lastRoleId, _ := service.RoleRepository.GetLastRoleId()
	if lastRoleId == "" {
		lastRoleId = "0"
	}

	roleId, _ := strconv.Atoi(lastRoleId)
	nextRoleId := roleId + 1
	nextRoleIdStr := strconv.Itoa(nextRoleId)

	createData := models.Role{
		Name:   request.Name,
		RoleId: nextRoleIdStr,
	}

	role, err := service.RoleRepository.Create(createData)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	resultData := ResultModel{
		Uid:    role.Uid.String(),
		Name:   role.Name,
		RoleId: role.RoleId,
	}

	result.SetOK(resultData)
	return result, nil
}
