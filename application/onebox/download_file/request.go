package downloadfile

import (
	"fmt"
	"net/url"

	"github.com/patcharp/golib/requests"
)

func Request(request RequestModel, service Service) (*ResultModel, error) {

	headers := map[string]string{
		"Accept":        "application/json",
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + service.Token,
	}

	baseUrl, _ := url.Parse(service.Url + "/system/api/v2/downloads_files_as_base64")
	params := url.Values{}
	params.Add("file_id", request.FileID)
	params.Add("account_id", request.AccountID)
	baseUrl.RawQuery = params.Encode()

	fmt.Println("Request URL : ", baseUrl.String())

	resp, err := requests.Get(baseUrl.String(), headers, nil, 500)
	if err != nil {
		fmt.Println("Requests Download File Error : ", err)
		return nil, err
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("Requests Download File Error : %s", string(resp.Body))
	}

	fmt.Println("Response Download File : ", string(resp.Body))
	result := ResultModel{
		Status: fmt.Sprintf("%d", resp.Code),
		Result: string(resp.Body),
	}

	return &result, nil
}
