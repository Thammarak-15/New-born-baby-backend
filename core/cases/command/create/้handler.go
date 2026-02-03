package create

import (
	"fmt"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
	"time"
)

func (service *CreateCaseService) Handler(c ctx.Context, request RequestModel) (responseapi.Result, error) {
	result := responseapi.Result{}

	// แปลงวันที่จาก String เป็น time.Time
	dotBaby, err := time.Parse("2006-01-02", request.DOTBabyStr)
	if err != nil {
		result.SetBadRequest("dot_baby_str", "Invalid date format (YYYY-MM-DD)")
		return result, nil
	}

	// เตรียมข้อมูลสำหรับบันทึกเคส
	createData := models.Cases{
		PatientUid: &request.PatientUid,
		DOTBaby:    &dotBaby,
		Status:     request.Status,
		StatusDesc: request.StatusDesc,
	}

	if _, err := service.CasesRepo.Create(&createData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	if len(request.FileUids) > 0 {

		updateData := map[string]interface{}{
			"is_temp":   false,
			"cases_uid": createData.Uid,
		}

		if err := service.FilesRepo.UpdateStatusByUids(request.FileUids, updateData); err != nil {
			fmt.Printf("Warning: Failed to confirm files for case %s: %v\n", createData.Uid, err)
		}
	}

	resultData := ResultModel{
		Uid:        createData.Uid.String(),
		PatientUid: createData.PatientUid.String(),
		DOTBabyStr: dotBaby.Format("2006-01-02"),
		Status:     createData.Status,
		StatusDesc: createData.StatusDesc,
	}

	result.SetOK(resultData)
	return result, nil
}
