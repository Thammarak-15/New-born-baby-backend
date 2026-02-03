package create

import (
	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
	"time"

	"github.com/golang-jwt/jwt/v4"
	uuid "github.com/satori/go.uuid"
)

func (service *CreateCaseService) Handler(c ctx.Context, request RequestModel) (responseapi.Result, error) {
	claimJwt := c.GetJWT()
	claims := claimJwt.Claims.(jwt.MapClaims)
	memberUid := claims["uid"].(string)

	result := responseapi.Result{}

	memberUUid, err := uuid.FromString(memberUid)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	// แปลงวันที่จาก String เป็น time.Time
	dotBaby, err := time.Parse("2006-01-02", request.DOTBaby)
	if err != nil {
		result.SetBadRequest("dot_baby_str", "Invalid date format (YYYY-MM-DD)")
		return result, nil
	}

	// เตรียมข้อมูลสำหรับบันทึกเคส
	createData := models.Cases{
		MomUid:     &request.MomUid,
		DOTBaby:    &dotBaby,
		Status:     request.Status,
		StatusDesc: request.StatusDesc,
		CreatedBy:  &memberUUid,
	}

	if _, err := service.CasesRepository.Create(&createData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	if len(request.FileUids) > 0 {

		updateData := map[string]interface{}{
			"is_temp":   false,
			"cases_uid": createData.Uid,
		}

		if err := service.FilesRepository.UpdateStatusByUids(request.FileUids, updateData); err != nil {
			fmt.Printf("Warning: Failed to confirm files for case %s: %v\n", createData.Uid, err)
		}
	}

	resultData := ResultModel{
		Uid:        createData.Uid.String(),
		MomUid:     createData.MomUid.String(),
		DOTBabyStr: dotBaby.Format("2006-01-02"),
		Status:     createData.Status,
		StatusDesc: createData.StatusDesc,
	}

	result.SetOK(resultData)
	return result, nil
}
