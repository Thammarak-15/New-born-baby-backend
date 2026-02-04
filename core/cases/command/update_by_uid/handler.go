package update

import (
	// "fmt"
	ctx "new-born-baby-backend/framework/fiber"
	helpers "new-born-baby-backend/helpers/email"
	responseApi "new-born-baby-backend/helpers/models/response_api"
)

func (service *UpdateCaseService) Handler(c ctx.Context, uid string, request RequestModel) (responseApi.Result, error) {
	result := responseApi.Result{}

	getCase, _ := service.CasesRepository.GetByUid(uid)
	if getCase == nil {
		result.SetNotFound("Case is not found")
		return result, nil
	}

	updateData, err := Validate(request)
	if err != nil {
		result.SetBadRequest(err.Error(), err.Error())
		return result, err
	}

	if err := service.CasesRepository.UpdateByUid(uid, updateData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	UpdateCase, _ := service.CasesRepository.GetByUid(uid)

	resultData := ResultModel{
		Uid:          UpdateCase.Uid.String(),
		MomUid:       UpdateCase.MomUid.String(),
		Status:       UpdateCase.Status,
		StatusDesc:   UpdateCase.StatusDesc,
		UpdatedAt:    &UpdateCase.UpdatedAt,
		UpdatedAtStr: UpdateCase.UpdatedAt.Format("2006-01-02 15:04"),
	}

	//ส่งอีเมลแจ้งเตือนสถานะเคส

	detailMom, err := service.MomRepository.GetByUid(uid)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}
	notificationEmail := helpers.RequestSendMailTemplateDefualtModel{
		TemplateType:  "case",
		Firstname:     detailMom.Firstname,
		Lastname:      detailMom.Lastname,
		ReceiverEmail: detailMom.Email,
		SubjectEmail:  "ขอแสดงความยินดีคุณแม่มือใหม่ยินดีด้วยค่ะ รูปภาพลูกน้อยของคุณแม่จากโรงพยาบาลพญาไท",
	}

	helpers.SendMailTemplateDefualt(notificationEmail)

	result.SetOK(resultData)
	return result, nil
}
