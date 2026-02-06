package savefile

import (
	"fmt"
	entitiesmodel "new-born-baby-backend/integration/entities_model"

	saveFileOnebox "new-born-baby-backend/application/onebox/upload_business"
	configEnv "new-born-baby-backend/config/env"
	ctx "new-born-baby-backend/framework/fiber"
	helperFile "new-born-baby-backend/helpers/file"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *SaveFileService) Handler(c ctx.Context, request RequestModel) (responseapi.Result, error) {
	result := responseapi.Result{}
	getUser, err := sv.MemberRepository.GetByUsername(configEnv.GetCfg().OneId.Username)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	reqSaveFile := saveFileOnebox.RequestModel{}
	reqSaveFile.File = request.File
	// reqSaveFile.AccountId = getAccount.Result[0].AccountId
	reqSaveFile.BizId = configEnv.GetCfg().BizId
	reqSaveFile.FolderPath = "news-image"
	// reqSaveFile.UrlDownloads = "N"
	reqSaveFile.NotCheckStorage = "Y"
	reqSaveFile.OneIdUserId = getUser.OneId
	reqSaveFile.Permission = "06"
	reqSaveFile.PermissionSetting = []string{getUser.OneId}
	reqSaveFile.PermissionType = "account"
	serviceOneboxSave := saveFileOnebox.Service{}
	serviceOneboxSave.Url = configEnv.GetCfg().Onebox.Url
	serviceOneboxSave.Token = configEnv.GetCfg().Onebox.Key
	fmt.Println("save file -->", reqSaveFile)
	saveFile, err := saveFileOnebox.Request(reqSaveFile, serviceOneboxSave)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}
	if len(saveFile.Data) == 0 {
		result.SetBadRequest("File not found", "")
		return result, nil
	}
	fileId := saveFile.Data[0].FileId

	// Store in NewsImage

	typeFile, mime, err := helperFile.CheckFileType(request.File)
	_ = mime

	newsImage := entitiesmodel.Files{
		FileId: fileId,
		Type:   typeFile,
		IsTemp: true,
	}
	createImage, err := sv.FilesRepository.Create(&newsImage)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}
	// Generate Proxy URL
	imageURL := fmt.Sprintf("%s/backend/api/v1/image-proxy/%s", configEnv.GetCfg().ServerConfig.Host, createImage.Uid)

	if err := sv.FilesRepository.Update(createImage.Uid.String(), map[string]interface{}{"image_url": imageURL}); err != nil {
		result.SetInternalServerError()
		return result, err
	}
	result.SetOK(ResultModel{
		Uid:      createImage.Uid.String(),
		ImageURL: imageURL,
	})
	return result, nil
}
