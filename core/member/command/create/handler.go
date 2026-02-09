package create

import (
	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPassword "new-born-baby-backend/helpers/password"
	models "new-born-baby-backend/integration/entities_model"
	"strings"

	"github.com/golang-jwt/jwt/v4"
)

func (service *CreateService) Handler(c ctx.Context, request RequestModel) (responseApi.Result, error) {
	claimJwt := c.GetJWT()
	claims := claimJwt.Claims.(jwt.MapClaims)
	roleId := claims["role_id"].(string)
	_ = roleId

	result := responseApi.Result{}

	checkMember, _ := service.MemberRepository.GetByUsername(request.Username)
	if checkMember != nil {
		result.SetRequestAlreadyExist("Member")
		return result, fmt.Errorf("Username Is Already")
	}

	setRole := strings.TrimSpace(request.RoleId)

	password := helperPassword.GenPassword()
	hashPassword, _ := helperPassword.HashPassword(password)

	createData := models.Member{
		Username:  request.Username,
		Password:  hashPassword,
		Firstname: request.Firstname,
		Lastname:  request.Lastname,
		Email:     request.Email,
		Phone:     request.Phone,
		RoleId:    setRole,
	}

	isActive := false
	if strings.ToLower(strings.TrimSpace(request.IsActive)) == "y" {
		isActive = true
	}
	createData.IsActive = isActive

	isOneId := false
	if strings.ToLower(strings.TrimSpace(request.IsOneId)) == "y" {
		isOneId = true
	}
	createData.IsOneId = isOneId

	if err := service.MemberRepository.Create(createData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getMember, _ := service.MemberRepository.GetByUsername(createData.Username)
	if getMember == nil {
		result.SetInternalServerError()
		return result, fmt.Errorf("Not Found Member")
	}

	resultData := ResultModel{
		Uid:       getMember.Uid.String(),
		Username:  getMember.Username,
		Password:  password,
		Firstname: getMember.Firstname,
		Lastname:  getMember.Lastname,
		Email:     getMember.Email,
		Phone:     getMember.Phone,
		RoleId:    getMember.RoleId,
		IsActive:  getMember.IsActive,
		IsOneId:   getMember.IsOneId,
	}

	result.SetOK(resultData)
	return result, nil
}
