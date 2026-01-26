package getaccount

import (
	"bytes"
	"encoding/json"
	"fmt"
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

	fmt.Println("token-->", service.Token)

	baseUrl, _ := url.Parse(service.Url + "/system/api/v2/get_account_byuserid")
	body, _ := json.Marshal(request)
	fmt.Println("Request Body : ", string(body))
	fmt.Println("Request URL : ", baseUrl)

	resp, err := requests.Post(baseUrl.String(), headers, bytes.NewReader(body), 500)
	if err != nil {
		fmt.Println("Requests Post Member Error : ", err)
		return nil, err
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("Requests Post Member Error : %s", string(resp.Body))
	}
	fmt.Println("resp onebox get account--->", string(resp.Body))

	if err := json.Unmarshal(resp.Body, &result); err != nil {
		fmt.Println("error unmarshal", err)
		return nil, err
	}

	return &result, nil
}
