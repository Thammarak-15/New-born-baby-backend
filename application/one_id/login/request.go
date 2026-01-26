package login

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"

	configEnv "new-born-baby-backend/config/env"

	"github.com/patcharp/golib/requests"
)

func Request(request RequestModel) (*ResultModel, error) {

	result := ResultModel{}
	headers := map[string]string{
		"Accept":       "application/json",
		"Content-Type": "application/json",
	}

	baseUrl, _ := url.Parse(configEnv.GetCfg().OneId.Url + "/api/oauth/getpwd")
	body, _ := json.Marshal(request)
	fmt.Println("Request Body : ", string(body))
	fmt.Println("Request URL : ", baseUrl)
	fmt.Println("env -->", configEnv.GetCfg().Env)

	resp, err := requests.Post(baseUrl.String(), headers, bytes.NewReader(body), 500)
	// response, _ := json.Marshal(resp.Body)
	// fmt.Println("Response Body : ", string(response))
	if err != nil {
		fmt.Println("Requests Post Member Error : ", err)
		return nil, err
	}
	if resp.Code != 200 {
		return nil, fmt.Errorf("Requests Post Member Error : %s", string(resp.Body))
	}

	if err := json.Unmarshal(resp.Body, &result); err != nil {
		fmt.Println("error unmarshal", err)
		return nil, err
	}

	return &result, nil
}
