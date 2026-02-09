package update

import (
	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"

	"github.com/golang-jwt/jwt/v4"
)

func (service *UpdateByUidService) Handler(c ctx.Context, uid string, request RequestModel) (responseApi.Result, error) {
	claimJwt := c.GetJWT()
	claims := claimJwt.Claims.(jwt.MapClaims)
	roleId := claims["role_id"].(string)
	_ = roleId

	result := responseApi.Result{}

	checkMember, _ := service.MemberRepository.GetByUid(uid)
	if checkMember == nil {
		result.SetNotFound("Member")
		return result, fmt.Errorf("Not Found Member")
	}

	checkDupMemberUsername, _ := service.MemberRepository.GetCheckMemberUsername(checkMember.Uid.String(), request.Username)
	if checkDupMemberUsername != nil {
		result.SetRequestAlreadyExist("Member")
		return result, fmt.Errorf("Username Is Already")
	}

	updateData, err := Validate(request)
	if err != nil {
		result.SetBadRequest(err.Error(), err.Error())
		return result, err
	}

	if err := service.MemberRepository.UpdateByUid(uid, updateData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getDetail, _ := service.MemberRepository.GetByUid(uid)
	if getDetail == nil {
		result.SetNotFound("Member")
		return result, fmt.Errorf("Not Found Member")
	}

	resultData := ResultModel{
		Uid:       getDetail.Uid.String(),
		Username:  getDetail.Username,
		Firstname: getDetail.Firstname,
		Lastname:  getDetail.Lastname,
		Email:     getDetail.Email,
		Phone:     getDetail.Phone,
		RoleId:    getDetail.RoleId,
		IsActive:  getDetail.IsActive,
		IsOneId:   getDetail.IsOneId,
	}

	result.SetOK(resultData)
	return result, nil
}
