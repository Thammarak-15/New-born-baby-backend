package delete_by_uid

import (
	// configEnv "new-born-baby-backend/config/env"
	"fmt"
	"new-born-baby-backend/config/cache"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	"strings"
	// "github.com/golang-jwt/jwt/v4"
)

func (service *DeleteByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	// claimJwt := c.GetJWT()
	// claims := claimJwt.Claims.(jwt.MapClaims)
	// roleId := claims["role_id"].(string)
	// _ = roleId

	result := responseApi.Result{}

	getMember, _ := service.MemberRepository.GetByUid(uid)
	if getMember == nil {
		result.SetNotFound("Member")
		return result, fmt.Errorf("Not Found Member")
	}

	if err := service.MemberRepository.DeleteByUid(getMember.Uid.String()); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	sessionID := "session-new-born::" + strings.Replace(getMember.Uid.String(), "-", "", -1)
	cache.DelCache(sessionID)

	result.SetOK(nil)
	return result, nil
}
