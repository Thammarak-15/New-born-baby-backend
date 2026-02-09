package update

import (
	countStatus "new-born-baby-backend/const/status"
	ctx "new-born-baby-backend/framework/fiber"
	helpers "new-born-baby-backend/helpers/email"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	"strings"

	"github.com/golang-jwt/jwt/v4"
	uuid "github.com/satori/go.uuid"
)

func (service *UpdateByUidService) Handler(c ctx.Context, uid string, request RequestModel) (responseApi.Result, error) {
	claimJwt := c.GetJWT()
	claims := claimJwt.Claims.(jwt.MapClaims)
	memberUid := claims["uid"].(string)

	result := responseApi.Result{}

	memberUUid, err := uuid.FromString(memberUid)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	request.ApproveBy = memberUUid.String()

	getCase, _ := service.CasesRepository.GetByUid(uid)
	if getCase == nil {
		result.SetNotFound("Case")
		return result, nil
	}

	updateData, err := Validate(request)
	if err != nil {
		result.SetBadRequest(err.Error(), err.Error())
		return result, err
	}

	if err := service.CasesRepository.UpdateByUid(getCase.Uid.String(), updateData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	getAfterUpdate, _ := service.CasesRepository.GetByUid(getCase.Uid.String())

	resultData := ResultModel{
		CasesUid:       getAfterUpdate.Uid.String(),
		MomUid:         getAfterUpdate.MomUid.String(),
		Status:         getAfterUpdate.Status,
		StatusDesc:     getAfterUpdate.StatusDesc,
		ExpireDateType: getAfterUpdate.ExpireDateType,
		ExpireDate:     getAfterUpdate.ExpireDate,
		ExpireDateStr:  getAfterUpdate.ExpireDateStr,
		Remark:         getAfterUpdate.Remark,
		ApproveAt:      getAfterUpdate.ApproveAt,
		ApproveAtStr:   getAfterUpdate.ApproveAtStr,
		UpdatedAt:      &getAfterUpdate.UpdatedAt,
		UpdatedAtStr:   getAfterUpdate.UpdatedAt.Format("2006-01-02 15:04"),
	}

	if strings.ToLower(request.Status) == strings.ToLower(countStatus.Approve) {
		getMom, _ := service.MomRepository.GetByUid(getCase.MomUid.String())
		if getMom == nil {
			result.SetNotFound("Mom")
			return result, err
		}
		notificationEmail := helpers.RequestSendMailTemplateDefualtModel{
			TemplateType:  "case",
			Firstname:     getMom.Firstname,
			Lastname:      getMom.Lastname,
			Link:          "/",
			ReceiverEmail: getMom.Email,
			SubjectEmail:  "ขอแสดงความยินดีคุณแม่มือใหม่ยินดีด้วยค่ะ รูปภาพลูกน้อยของคุณแม่จากโรงพยาบาลพญาไท",
		}
		helpers.SendMailTemplateDefualt(notificationEmail)
	}

	result.SetOK(resultData)
	return result, nil
}
