package get_by_uid

import (
	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *GetByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}

	getMember, _ := service.MemberRepository.GetByUid(uid)
	if getMember == nil {
		result.SetNotFound("member")
		return result, fmt.Errorf("Not Found Member")
	}

	resultData := ResultModel{
		Uid:       getMember.Uid.String(),
		Username:  getMember.Username,
		FirstName: getMember.FirstName,
		LastName:  getMember.LastName,
		Email:     getMember.Email,
		Phone:     getMember.Phone,
		RoleId:    getMember.RoleId,
		IsActive:  getMember.IsActive,
		IsOneId:   getMember.IsOneId,
	}

	result.SetOK(resultData)
	return result, nil
}
