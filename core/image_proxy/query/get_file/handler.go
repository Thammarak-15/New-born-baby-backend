package getfile

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	oneIdLogin "new-born-baby-backend/application/one_id/login"
	downloadFileOnebox "new-born-baby-backend/application/onebox/download_file"
	getAccountOnebox "new-born-baby-backend/application/onebox/get_account"
	"new-born-baby-backend/config/cache"
	configEnv "new-born-baby-backend/config/env"
	ctx "new-born-baby-backend/framework/fiber"
	"strings"
	"time"

	configCache "new-born-baby-backend/config/cache"
)

type FileCachedData struct {
	Data     []byte `json:"data"`
	MimeType string `json:"mime_type"`
}

func (sv *GetFileService) Handler(c ctx.Context) ([]byte, string, error) {

	oneIdModel := oneIdLogin.RequestModel{}
	oneIdModel.ClientId = configEnv.GetCfg().OneId.ClientId
	oneIdModel.ClientSecret = configEnv.GetCfg().OneId.ClientSecret
	oneIdModel.Username = configEnv.GetCfg().OneId.Username
	oneIdModel.Password = configEnv.GetCfg().OneId.Password
	oneIdModel.GrantType = "password"

	loginOneIdSv, err := oneIdLogin.Request(oneIdModel)
	if err != nil {
		return nil, "", err
	}
	tokenOneId := loginOneIdSv.AccessToken

	fileID := c.Params("uid")
	if fileID == "" {
		return nil, "", nil
	}

	// Check Cache
	cacheKey := fmt.Sprintf("image_proxy:file:%s", fileID)
	var cachedData FileCachedData
	if err := configCache.GetCacheData(cacheKey, &cachedData); err == nil && len(cachedData.Data) > 0 {
		fmt.Println("image proxy: fetch from cache (binary)", fileID)
		return cachedData.Data, cachedData.MimeType, nil
	}

	imageDetail, err := sv.FilesRepository.GetByUid(fileID)
	if err != nil {
		return nil, "", err
	}

	reqOnebox := getAccountOnebox.RequestModel{}
	reqOnebox.Accesstoken = tokenOneId

	serviceOnebox := getAccountOnebox.Service{}
	serviceOnebox.Url = configEnv.GetCfg().Onebox.Url
	serviceOnebox.Token = configEnv.GetCfg().Onebox.Key

	getAccount, err := getAccountOnebox.Request(reqOnebox, serviceOnebox)
	if err != nil {
		return nil, "", err
	}

	reqDownload := downloadFileOnebox.RequestModel{
		FileID:    imageDetail.Uid.String(),
		AccountID: getAccount.Result[0].AccountId,
	}

	downloadResult, err := downloadFileOnebox.Request(reqDownload, downloadFileOnebox.Service(serviceOnebox))
	if err != nil {
		return nil, "", err
	}

	if downloadResult.Status != "200" {
		return nil, "", fmt.Errorf("download status: %s", downloadResult.Status)
	}

	var img struct {
		Result string `json:"result"`
	}
	if err := json.Unmarshal([]byte(downloadResult.Result), &img); err != nil {
		return nil, "", err
	}

	base64Data := strings.TrimSpace(img.Result)
	base64Data = strings.ReplaceAll(base64Data, "\n", "")

	data, err := base64.RawStdEncoding.DecodeString(base64Data)
	if err != nil {
		data, err = base64.StdEncoding.DecodeString(base64Data)
		if err != nil {
			return nil, "", err
		}
	}

	mime := http.DetectContentType(data)

	// Set Cache
	// Skip cache for video files or files larger than 10MB
	if !strings.HasPrefix(mime, "video/") && len(data) <= 10*1024*1024 {
		cachedData = FileCachedData{
			Data:     data,
			MimeType: mime,
		}
		if err := cache.SetCacheData(cacheKey, cachedData, 1*time.Hour); err != nil {
			fmt.Println("image proxy: set cache error:", err)
		}
	}

	return data, mime, nil
}
