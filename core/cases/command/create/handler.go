package create

import (
	"fmt"
	constStatus "new-born-baby-backend/const/status"
	ctx "new-born-baby-backend/framework/fiber"
	helperConvert "new-born-baby-backend/helpers/convert"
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

	momUUid, err := uuid.FromString(request.MomUid)
	if err != nil {
		result.SetBadRequest("mom_uid is invalid", "mom_uid is invalid")
		return result, err
	}

	createData := models.Cases{
		MomUid:     &momUUid,
		Status:     constStatus.Edited,
		StatusDesc: constStatus.EditedDesc,
		CreatedBy:  &memberUUid,
	}

	createCase, err := service.CasesRepository.Create(&createData)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	if len(request.Childrens) > 0 {
		createDataChildren := make([]models.Children, 0)
		for _, row := range request.Childrens {

			layout := "2006-01-02 15:04"
			dotTime, err := time.Parse(layout, row.DOT)
			if err != nil {
				result.SetBadRequest("Invalid dot date format (YYYY-MM-DD)", "Invalid dot date format (YYYY-MM-DD)")
				return result, nil
			}

			setData := models.Children{
				CasesUid:  &createCase.Uid,
				MomUid:    createCase.MomUid,
				Firstname: row.Firstname,
				Lastname:  row.Lastname,
				Hn:        row.Hn,
				DOT:       &dotTime,
				DOTStr:    row.DOT,
				Weight:    helperConvert.ConvertSToF(row.Weight),
				Height:    helperConvert.ConvertSToF(row.Height),
				Sex:       row.Sex,
			}
			createDataChildren = append(createDataChildren, setData)
		}

		service.ChildrenRepository.CreateBulk(createDataChildren)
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
		CaseUid:      createCase.Uid.String(),
		MomUid:       createCase.MomUid.String(),
		Status:       createCase.Status,
		StatusDesc:   createCase.StatusDesc,
		CreatedAt:    &createCase.CreatedAt,
		CreatedAtStr: createCase.CreatedAt.Format("2006-01-02 15:04"),
		FileUids:     request.FileUids,
		Childrens:    request.Childrens,
	}

	result.SetOK(resultData)
	return result, nil
}
