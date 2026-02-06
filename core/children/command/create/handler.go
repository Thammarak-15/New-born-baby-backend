package create

import (
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
	"strconv"
	"time"

	uuid "github.com/satori/go.uuid"
)

func (service *CreateService) Handler(c ctx.Context, request RequestModel) (responseapi.Result, error) {
	result := responseapi.Result{}

	// 1. ตรวจสอบ MomUid
	parsedMomUid, err := uuid.FromString(request.MomUid)
	if err != nil {
		result.SetBadRequest("mom_uid", "Invalid UID format")
		return result, nil
	}
	checkMom, err := service.MomRepository.GetByUid(request.MomUid)
	if err != nil || checkMom == nil {
		result.SetNotFound("Not Fround mom_uid")
		return result, err
	}

	checkHn, err := service.ChilderRepository.GetByHn(request.Hn)
	if err != nil && err.Error() != "record not found" {
		result.SetInternalServerError()
		return result, err
	}
	if checkHn != nil {
		result.SetBadRequest("hn", "HN have Already")
		return result, nil
	}

	parsedCasesUid, err := uuid.FromString(request.CasesUid)
	if err != nil {
		result.SetBadRequest("cases_uid", "รูปแบบ Case UID ไม่ถูกต้อง")
		return result, nil
	}
	checkCase, err := service.CasesRepository.GetByUid(request.CasesUid)
	if err != nil || checkCase == nil {
		result.SetNotFound("Not Fround case_uid")
		return result, err
	}

	// 5. เตรียมข้อมูลสำหรับบันทึก (Single Record)
	weight, _ := strconv.ParseFloat(request.Weight, 64)
	height, _ := strconv.ParseFloat(request.Height, 64)

	dotTime, err := time.Parse("2006-01-02 15:04", request.DOT)

	createData := models.Children{
		CasesUid:  &parsedCasesUid,
		MomUid:    &parsedMomUid,
		Firstname: request.Firstname,
		Lastname:  request.Lastname,
		Hn:        request.Hn,
		DOT:       &dotTime,
		DOTStr:    dotTime.Format("2006-01-02 15:04"),
		Weight:    weight,
		Height:    height,
		Sex:       request.Sex,
	}

	// 6. บันทึกลง Database
	if err := service.ChilderRepository.Create(&createData); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	// 7. ดึงข้อมูลกลับมาเพื่อทำ Response
	getChildren, err := service.ChilderRepository.GetByUid(createData.Uid.String())
	if err != nil || getChildren == nil {
		result.SetInternalServerError()
		return result, err
	}

	resultData := ResultModel{
		CasesUid:     getChildren.CasesUid.String(),
		MomUid:       getChildren.MomUid.String(),
		Uid:          getChildren.Uid.String(),
		Firstname:    getChildren.Firstname,
		Lastname:     getChildren.Lastname,
		Hn:           getChildren.Hn,
		Dot:          getChildren.DOT,
		DOTStr:       getChildren.DOT.Format("2006-01-02 15:04"),
		Weight:       getChildren.Weight,
		Height:       getChildren.Height,
		Sex:          getChildren.Sex,
		CreatedAt:    &getChildren.CreatedAt,
		CreatedAtStr: getChildren.CreatedAt.Format("2006-01-02 15:04"),
	}

	result.SetOK(resultData)
	return result, nil
}
