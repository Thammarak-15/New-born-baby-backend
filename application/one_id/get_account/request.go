package share_token

import (
	"encoding/json"
	"fmt"
	"net/url"

	configEnv "new-born-baby-backend/config/env"

	"github.com/patcharp/golib/requests"
)

func Request(request RequestModel) (*ResultModel, error) {

	result := ResultModel{}
	headers := map[string]string{
		"Accept":        "application/json",
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + request.AccessToken,
	}
	fmt.Println("Request Headers : ", headers)
	baseUrl, _ := url.Parse(configEnv.GetCfg().OneId.Url + "/api/account")
	fmt.Println("Request URL : ", baseUrl)
	fmt.Println("env -->", configEnv.GetCfg().Env)
	resp, err := requests.Get(baseUrl.String(), headers, nil, 500)
	fmt.Println("Response Body : ", string(resp.Body))
	if err != nil {
		fmt.Println("Requests Get account Error : ", err)
		return nil, err
	}

	if resp.Code != 200 {
		return nil, fmt.Errorf("Requests Get account Error : %s", resp.Body)
	}

	if err := json.Unmarshal(resp.Body, &result); err != nil {
		fmt.Println("error unmarshal", err)
		return nil, err
	}

	return &result, nil
}
