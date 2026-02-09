package delete_by_uid

import (
	deleteFileOnebox "new-born-baby-backend/application/onebox/delete_file"
	configEnv "new-born-baby-backend/config/env"
	ctx "new-born-baby-backend/framework/fiber"
	responseApi "new-born-baby-backend/helpers/models/response_api"
	models "new-born-baby-backend/integration/entities_model"
)

func (service *DeleteByUidService) Handler(c ctx.Context, uid string) (responseApi.Result, error) {
	result := responseApi.Result{}

	getCase, _ := service.CasesRepository.GetByUid(uid)
	if getCase == nil {
		result.SetNotFound("Case")
		return result, nil
	}

	if err := service.CasesRepository.DeleteByUid(getCase.Uid.String()); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	if err := service.ChildrenRepository.DeleteByOtherUid("", getCase.Uid.String(), ""); err != nil {
		result.SetInternalServerError()
		return result, err
	}

	filter := models.Files{
		CasesUid: &getCase.Uid,
	}
	listFiles, _ := service.FilesRepository.GetManyByFilter(filter)
	if len(listFiles) > 0 {
		getMember, _ := service.MemberRepository.GetByUsername(configEnv.GetCfg().OneId.Username)

		for _, row := range listFiles {
			req := deleteFileOnebox.RequestModel{
				BizId:    configEnv.GetCfg().BizId,
				OneId:    getMember.OneId,
				DataId:   row.FileId,
				DataType: "file",
			}
			deleteFileOnebox.Request(req, deleteFileOnebox.Service{
				Url:   configEnv.GetCfg().Onebox.Url,
				Token: configEnv.GetCfg().Onebox.Key,
			})
		}

		service.FilesRepository.DeleteByCaseUid(getCase.Uid.String())
	}

	result.SetOK(nil)
	return result, nil
}
