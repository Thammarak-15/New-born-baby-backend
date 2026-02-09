package upload_business

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/url"

	"github.com/patcharp/golib/requests"
)

func Request(request RequestModel, service Service) (*ResultModel, error) {

	result := ResultModel{}
	headers := map[string]string{
		"Accept":        "application/json",
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + service.Token,
	}

	baseUrl, _ := url.Parse(service.Url + "/system/api/v6/save/file/business")
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	file, err := request.File.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	part, err := writer.CreateFormFile("file", request.File.Filename)
	if err != nil {
		return nil, err
	}

	if _, err := io.Copy(part, file); err != nil {
		return nil, err
	}

	_ = writer.WriteField("oneid_user_id", request.OneIdUserId)
	_ = writer.WriteField("biz_id", request.BizId)
	_ = writer.WriteField("folder_path", request.FolderPath)
	_ = writer.WriteField("permission_type", request.PermissionType)
	permissionSettingJson, _ := json.Marshal(request.PermissionSetting)
	_ = writer.WriteField("permission_setting", string(permissionSettingJson))

	_ = writer.WriteField("permission", request.Permission)
	_ = writer.WriteField("not_check_storage", request.NotCheckStorage)
	writer.Close()

	headers["Content-Type"] = writer.FormDataContentType()

	// fmt.Println(headers)
	// fmt.Println("body-->", body)
	fmt.Println(baseUrl.String())

	resp, err := requests.Post(baseUrl.String(), headers, body, 0)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	fmt.Println("resp --->", string(resp.Body))

	if err := json.Unmarshal(resp.Body, &result); err != nil {
		fmt.Println(err)
		return nil, err
	}

	return &result, nil
}
