package deletefile

import (
	deleteFileOnebox "new-born-baby-backend/application/onebox/delete_file"
	configEnv "new-born-baby-backend/config/env"
	ctx "new-born-baby-backend/framework/fiber"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *DeleteFileService) Handle(c ctx.Context, request RequestModel) (responseapi.Result, error) {
	result := responseapi.Result{}

	newsImage, err := sv.FileRepository.GetByUid(request.Uid)
	if err != nil {
		result.SetNotFound("Not Found File")
		return result, nil
	}
	if newsImage == nil {
		result.SetNotFound("Not Found File")
		return result, nil
	}
	getUser, err := sv.MemberRepository.GetByUsername(configEnv.GetCfg().OneId.Username)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	reqSaveFile := deleteFileOnebox.RequestModel{}
	reqSaveFile.BizId = configEnv.GetCfg().BizId
	reqSaveFile.DataId = newsImage.FileId
	reqSaveFile.DataType = "file"
	reqSaveFile.OneId = getUser.OneId

	serviceOneboxSave := deleteFileOnebox.Service{}
	serviceOneboxSave.Url = configEnv.GetCfg().Onebox.Url
	serviceOneboxSave.Token = configEnv.GetCfg().Onebox.Key

	saveFile, err := deleteFileOnebox.Request(reqSaveFile, serviceOneboxSave)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	if saveFile != nil {
		if err := sv.FileRepository.Delete(request.Uid); err != nil {
			result.SetInternalServerError()
			return result, err
		}
	}
	result.SetOK(nil)
	return result, nil
}
