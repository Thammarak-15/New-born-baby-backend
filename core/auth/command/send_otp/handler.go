package send_otp

import (
	ctx "new-born-baby-backend/framework/fiber"
	helpers "new-born-baby-backend/helpers/email"
	helperGen "new-born-baby-backend/helpers/generation"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPassword "new-born-baby-backend/helpers/password"
	models "new-born-baby-backend/integration/entities_model"
	"time"
)

func (service *SendOTPService) Handler(c ctx.Context, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	getCase, err := service.CasesRepository.GetByUid(request.CasesUid)
	if err != nil || getCase == nil {
		result.SetNotFound("Case")
		return result, err
	}

	getMom, err := service.MomRepository.GetByUid(getCase.MomUid.String())
	if err != nil || getMom == nil {
		result.SetNotFound("Mom")
		return result, err
	}

	genOTP := helperGen.GenerateRandomOTP(6)
	refCode := helperGen.GenerateRefCode(6)
	hashOTP, err := helperPassword.HashPassword(genOTP)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	createData := &models.VerifyOTP{
		MomUid:    &getMom.Uid,
		TypeOTP:   "Email",
		OTPHash:   hashOTP,
		RefCode:   refCode,
		ExpiredAt: time.Now().Add(5 * time.Minute),
	}

	_, err = service.VerifyOTPRepository.Create(c, createData)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	notificationEmail := helpers.RequestSendMailTemplateDefualtModel{
		TemplateType:  "otp",
		OTP:           genOTP,
		RefCode:       refCode,
		ReceiverEmail: getMom.Email,
		SubjectEmail:  "แจ้งยืนยันรหัส OTP",
	}
	helpers.SendMailTemplateDefualt(notificationEmail)

	resultData := ResultModel{
		RefCode:   createData.RefCode,
		ExpiredAt: createData.ExpiredAt,
	}

	result.SetOK(resultData)
	return result, nil

}
