package getbycaseuid

import (
	"fmt"
	configEnv "new-born-baby-backend/config/env"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
	helperPassword "new-born-baby-backend/helpers/password"
)

func (sv *GetByCaseUidService) Handler(c ctx.Context, req *RequestModel) (responseapi.Result, error) {
	result := responseapi.Result{}
	imageData := make([]Image, 0)

	caseData, err := sv.CasesRepository.GetByUid(req.CaseUid)
	if err != nil {
		result.SetBadRequest("ไม่พบข้อมูลเคสนี้", "ไม่พบข้อมูลเคสนี้")
		return result, err
	}

	if req.Password != "" {
		if !helperPassword.CheckPasswordHash(req.Password, caseData.DOTBaby) {
			result.SetForbiddenResponse("วันเดือนปีเกิดไม่ถูกต้อง", "วันเดือนปีเกิดไม่ถูกต้อง")
			return result, fmt.Errorf("วันเดือนปีเกิดไม่ถูกต้อง")
		}
	}

	files, err := sv.FilesRepository.GetManyByCaseUid(req.CaseUid)
	if err != nil {
		return result, err
	}

	if len(files) > 0 {
		for _, x := range files {
			imageURL := fmt.Sprintf("%s/backend/api/v1/image-proxy/%s", configEnv.GetCfg().ServerConfig.Host, x.Uid.String())
			imageData = append(imageData, Image{
				Url: imageURL,
			})
		}
	}

	patientData, err := sv.PatientRepository.GetByUid(caseData.PatientUid.String())
	if err != nil {
		result.SetBadRequest("ไม่พบข้อมูลเคสนี้", "ไม่พบข้อมูลเคสนี้")
		return result, err
	}

	resultData := ResultModel{
		Firstname:   patientData.Firstname,
		Lastname:    patientData.Lastname,
		Hn:          patientData.Hn,
		MobilePhone: patientData.MobilePhone,
		UploadAt:    caseData.CreatedAt.Format("2006-01-02 15:04"),
		Email:       patientData.Email,
		Images:      imageData,
	}

	result.SetOK(resultData)
	return result, nil
}
