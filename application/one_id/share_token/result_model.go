package share_token

type ResultModel struct {
	Result string `json:"result"`
	Data   struct {
		ExpiredAt   string `json:"expired_at"`
		IssueAt     string `json:"issue_at"`
		SharedToken string `json:"shared_token"`
	} `json:"data"`
	Code int `json:"code"`
}
