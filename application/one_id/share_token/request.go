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

	baseUrl, _ := url.Parse(configEnv.GetCfg().OneId.Url + "/api/v2/service/shared-token")

	fmt.Println("env -->", configEnv.GetCfg().Env)
	resp, err := requests.Get(baseUrl.String(), headers, nil, 500)
	response, _ := json.Marshal(resp.Body)
	fmt.Println("Response Body : ", string(response))
	if err != nil {
		fmt.Println("Requests Get ShareToken Error : ", err)
		return nil, err
	}

	if err := json.Unmarshal(resp.Body, &result); err != nil {
		fmt.Println("error unmarshal", err)
		return nil, err
	}

	return &result, nil
}
