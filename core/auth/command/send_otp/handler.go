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

	mom, err := service.MomRepository.GetByUid(request.MomUid)
	if err != nil || mom == nil {
		result.SetNotFound("Mom not found")
		return result, err
	}

	hashOTP := helperGen.GenerateRandomOTP(6)
	refCode := helperGen.GenerateRefCode(4)
	hashedOTP, err := helperPassword.HashPassword(hashOTP)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	otpRecord := &models.VerifyOTP{
		MomUid:    &mom.Uid,
		TypeOTP:   "EMAIL",
		OTPHash:   hashedOTP,
		RefCode:   refCode,
		ExpiredAt: time.Now().Add(5 * time.Minute),
	}

	_, err = service.VerifyOTPRepository.Create(c, otpRecord)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	mom, err = service.MomRepository.GetByUid(request.MomUid)
	resultData := ResultModel{
		RefCode:   otpRecord.RefCode,
		ExpiredAt: otpRecord.ExpiredAt,
	}

	detailMom, err := service.MomRepository.GetByUid(request.MomUid)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}
	notificationEmail := helpers.RequestSendMailTemplateDefualtModel{
		TemplateType:  "otp",
		Firstname:     detailMom.Firstname,
		Lastname:      detailMom.Lastname,
		ReceiverEmail: detailMom.Email,
		SubjectEmail:  "ขอแสดงความยินดีคุณแม่มือใหม่ยินดีด้วยค่ะ รูปภาพลูกน้อยของคุณแม่จากโรงพยาบาลพญาไท",
	}
	helpers.SendMailTemplateDefualt(notificationEmail)

	result.SetOK(resultData)
	return result, nil

}
