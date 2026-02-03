package savefile

import (
	"fmt"
	oneIdLogin "new-born-baby-backend/application/one_id/login"
	entitiesmodel "new-born-baby-backend/integration/entities_model"

	getAccountOnebox "new-born-baby-backend/application/onebox/get_account"
	saveFileOnebox "new-born-baby-backend/application/onebox/upload_credential"
	configEnv "new-born-baby-backend/config/env"
	ctx "new-born-baby-backend/framework/fiber"
	helperFile "new-born-baby-backend/helpers/file"
	responseapi "new-born-baby-backend/helpers/models/response_api"
)

func (sv *SaveFileService) Handler(c ctx.Context, request RequestModel) (responseapi.Result, error) {
	result := responseapi.Result{}

	oneIdModel := oneIdLogin.RequestModel{}
	oneIdModel.ClientId = configEnv.GetCfg().OneId.ClientId
	oneIdModel.ClientSecret = configEnv.GetCfg().OneId.ClientSecret
	oneIdModel.Username = configEnv.GetCfg().OneId.Username
	oneIdModel.Password = configEnv.GetCfg().OneId.Password
	oneIdModel.GrantType = "password"

	loginOneIdSv, err := oneIdLogin.Request(oneIdModel)
	if err != nil {
		result.SetExternalServiceError(err.Error())
		return result, err
	}
	tokenOneId := loginOneIdSv.AccessToken

	reqOnebox := getAccountOnebox.RequestModel{}
	reqOnebox.Accesstoken = tokenOneId

	serviceOnebox := getAccountOnebox.Service{}
	serviceOnebox.Url = configEnv.GetCfg().Onebox.Url
	serviceOnebox.Token = configEnv.GetCfg().Onebox.Key

	getAccount, err := getAccountOnebox.Request(reqOnebox, serviceOnebox)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	reqSaveFile := saveFileOnebox.RequestModel{}
	reqSaveFile.File = request.File
	reqSaveFile.AccountId = getAccount.Result[0].AccountId
	reqSaveFile.BizId = configEnv.GetCfg().BizId
	reqSaveFile.FolderPath = "baby"
	reqSaveFile.UrlDownloads = "N"
	reqSaveFile.NotCheckStorage = "Y"
	serviceOneboxSave := saveFileOnebox.Service{}
	serviceOneboxSave.Url = configEnv.GetCfg().Onebox.Url
	serviceOneboxSave.Token = configEnv.GetCfg().Onebox.Key

	fmt.Println("save file -->", reqSaveFile)
	saveFile, err := saveFileOnebox.Request(reqSaveFile, serviceOneboxSave)
	if err != nil {
		result.SetInternalServerError()
		return result, err
	}

	// Store in NewsImage

	typeFile, mime, err := helperFile.CheckFileType(request.File)
	_ = mime

	newsImage := entitiesmodel.Files{
		FileId: saveFile.Data.Id,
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
