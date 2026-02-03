package verify_otp

import (
	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPassword "new-born-baby-backend/helpers/password"
	"time"
)

func (service *VerifyOTPService) Handler(c ctx.Context, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	verify, err := service.VerifyOTPRepository.GetByRefCode(c, request.RefCode)
	if err != nil {
		result.SetNotFound("OTP")
		return result, err
	}

	if verify.UsedAt != nil {
		result.SetRequestAlreadyExistMessage("OTP already used", "OTP already used")
		return result, fmt.Errorf("OTP already used")
	}

	if time.Now().After(verify.ExpiredAt) {
		result.SetBadRequest("OTP expired", "OTP expired")
		return result, fmt.Errorf("OTP expired")
	}

	if !helperPassword.CheckPasswordHash(request.OTP, verify.OTPHash) {
		result.SetForbiddenResponse("OTP is wrong", "OTP is wrong")
		return result, fmt.Errorf("OTP is wrong")
	}

	now := time.Now()
	updateData := map[string]interface{}{
		"used_at": now,
	}

	if err := service.VerifyOTPRepository.UpdateByUid(verify.Uid.String(), updateData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	resultData := ResultModel{}

	result.SetOK(resultData)
	return result, nil
}
