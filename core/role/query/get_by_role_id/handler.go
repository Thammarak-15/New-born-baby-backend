package get_by_role_id

import (
	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *GetByRoleIdService) Handler(c ctx.Context, roleId string) (responseApi.Result, error) {
	result := responseApi.Result{}

	getRole, _ := service.RoleRepository.GetByRoleId(roleId)
	if getRole == nil {
		result.SetNotFound("Role")
		return result, fmt.Errorf("Not Found Role")
	}

	resultData := ResultModel{
		Uid:    getRole.Uid.String(),
		Name:   getRole.Name,
		RoleId: getRole.RoleId,
	}

	result.SetOK(resultData)
	return result, nil
}
