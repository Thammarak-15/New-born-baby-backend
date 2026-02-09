package get_by_uid

import (
	"fmt"
	configEnv "new-born-baby-backend/config/env"
	ctx "new-born-baby-backend/framework/fiber"
	helperConvert "new-born-baby-backend/helpers/convert"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	helperPagination "new-born-baby-backend/helpers/pagination"
	models "new-born-baby-backend/integration/entities_model"
	"strings"
)

// ทำเผื่อไว้ แต่หลักๆ controller cases get_by_uid ใช้ handler เส้นเดียวกับ album
func (service *GetByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}

	getCase, _ := service.CasesRepository.GetByUid(uid)
	if getCase == nil {
		result.SetNotFound("Case")
		return result, nil
	}

	getMom, _ := service.MomRepository.GetByUid(getCase.MomUid.String())
	if getMom == nil {
		result.SetNotFound("Mom")
		return result, nil
	}

	filterChildren := models.Children{
		CasesUid: &getCase.Uid,
	}
	convertPagination := helperPagination.ConvertPagination("9999999", "1")
	listChildren, _ := service.ChildrenRepository.List(filterChildren, "", convertPagination.IntLimit, convertPagination.IntPage)

	// if request.Password != "" {
	// 	if isPass := helperPassword.MatchChildrenBirthday(request.Password, listChildren); isPass == false {
	// 		result.SetForbiddenResponse("วันเดินปีเกิดไม่ถูกต้อง", "วันเดินปีเกิดไม่ถูกต้อง")
	// 		return result, nil
	// 	}
	// }

	// เช็คมีไม่มีข้างล่าง
	getCreateBy, _ := service.MemberRepository.GetByUid(getCase.CreatedBy.String())
	getApproveBy, _ := service.MemberRepository.GetByUid(getCase.CreatedBy.String())

	childrenData := make([]Children, 0)
	if len(listChildren) > 0 {
		for _, row := range listChildren {
			setData := Children{
				Uid:       row.Uid.String(),
				Firstname: row.Firstname,
				Lastname:  row.Lastname,
				Hn:        row.Hn,
				DOT:       row.DOT,
				DOTStr:    row.DOTStr,
				Weight:    helperConvert.ConvertFToS(row.Weight),
				Height:    helperConvert.ConvertFToS(row.Height),
				Sex:       row.Sex,
			}

			childrenData = append(childrenData, setData)
		}
	}

	filterFile := models.Files{
		CasesUid: &getCase.Uid,
	}
	listFiles, err := service.FilesRepository.GetManyByFilter(filterFile)
	if err != nil {
		return result, err
	}

	imageData := make([]File, 0)
	videoData := make([]File, 0)
	if len(listFiles) > 0 {
		for _, row := range listFiles {
			setUrl := fmt.Sprintf("%s/backend/api/v1/image-proxy/%s", configEnv.GetCfg().ServerConfig.Host, row.Uid.String())

			setData := File{
				Uid: row.Uid.String(),
				Url: setUrl,
			}

			switch strings.ToLower(row.Type) {
			case "image":
				imageData = append(imageData, setData)
			case "video":
				videoData = append(videoData, setData)
			default:
				fmt.Println("unknown type uid:", row.Uid)
			}
		}
	}

	filterCount := models.Files{
		CasesUid: &getCase.Uid,
		Type:     "image",
	}
	countImage, _ := service.FilesRepository.CountManyByFilter(filterCount)
	filterCount.Type = "video"
	countVideo, _ := service.FilesRepository.CountManyByFilter(filterCount)
	countData := Count{
		Image: countImage,
		Video: countVideo,
	}

	resultData := ResultModel{
		CasesUid:     getCase.Uid.String(),
		MomUid:       getCase.MomUid.String(),
		Firstname:    getMom.Firstname,
		Lastname:     getMom.Lastname,
		NationalId:   getMom.NationalId,
		Hn:           getMom.Hn,
		MobilePhone:  getMom.MobilePhone,
		Email:        getMom.Email,
		Status:       getCase.Status,
		StatusDesc:   getCase.StatusDesc,
		CreatedAt:    &getCase.CreatedAt,
		CreatedAtStr: getCase.CreatedAt.Format("2006-01-02 15:04"),
		CreatedBy:    "",
		ApproveAt:    nil,
		ApproveAtStr: "",
		ApproveBy:    "",
		Childrens:    childrenData,
		Images:       imageData,
		Videos:       videoData,
		Counts:       countData,
	}

	if getCreateBy != nil {
		resultData.CreatedBy = getCreateBy.Firstname + " " + getCreateBy.Lastname
	}

	if getCase.ApproveAt != nil {
		resultData.ApproveAt = getCase.ApproveAt
		resultData.ApproveAtStr = getCase.ApproveAt.Format("2006-01-02 15:04")
		resultData.ApproveBy = getApproveBy.Firstname + " " + getApproveBy.Lastname
	}

	result.SetOK(resultData)
	return result, nil
}
