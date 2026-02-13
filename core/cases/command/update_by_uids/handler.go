package update

import (
	countStatus "new-born-baby-backend/const/status"
	ctx "new-born-baby-backend/framework/fiber"
	helperEmail "new-born-baby-backend/helpers/email"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
	"strings"

	"github.com/golang-jwt/jwt/v4"
	uuid "github.com/satori/go.uuid"
)

func (service *UpdateBulkService) Handler(c ctx.Context, request RequestModel) (responseApi.Result, error) {
	claimJwt := c.GetJWT()
	claims := claimJwt.Claims.(jwt.MapClaims)
	memberUid := claims["uid"].(string)

	result := responseApi.Result{}

	memberUUID, err := uuid.FromString(memberUid)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	request.ApproveBy = memberUUID.String()

	casesUids, updateData, err := ValidateBulk(request)
	if err != nil {
		result.SetBadRequest("request invalid", "request invalid")
		return result, err
	}

	if err := service.CasesRepository.UpdateBulk(casesUids, updateData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	if strings.ToLower(request.Status) == strings.ToLower(countStatus.Approve) {
		caseUids := make([]string, 0, len(request.Cases))
		for _, row := range request.Cases {
			caseUids = append(caseUids, row.CasesUid)
		}

		listCases, _ := service.CasesRepository.ListUnlimit(caseUids)

		momUids := make([]string, 0)
		momCheckUids := make(map[string]bool, 0)
		for _, row := range listCases {
			if !momCheckUids[row.MomUid.String()] {
				momUids = append(momUids, row.MomUid.String())
				momCheckUids[row.MomUid.String()] = true
			}
		}

		listMoms, _ := service.MomRepository.ListUnlimit(momUids)
		tempListMoms := make(map[string]models.Mom, len(listMoms))
		for _, row := range listMoms {
			tempListMoms[row.Uid.String()] = row
		}

		for _, row := range listCases {
			momDetail, ok := tempListMoms[row.MomUid.String()]
			if !ok || momDetail.Email == "" {
				continue
			}

			notificationEmail := helperEmail.RequestSendMailTemplateDefualtModel{
				TemplateType:  "case",
				FirstName:     momDetail.FirstName,
				LastName:      momDetail.LastName,
				Link:          "/",
				ReceiverEmail: momDetail.Email,
				SubjectEmail:  "ขอแสดงความยินดีคุณแม่มือใหม่ยินดีด้วยค่ะ รูปภาพลูกน้อยของคุณแม่จากโรงพยาบาลพญาไท",
			}
			helperEmail.SendMailTemplateDefualt(notificationEmail)
		}
	}

	result.SetOK(nil)
	return result, nil
}
