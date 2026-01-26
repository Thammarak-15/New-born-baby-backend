package getaccount

type RequestModel struct {
	Accesstoken string `json:"accesstoken"`
}

type Service struct {
	Url   string `json:"url"`
	Token string `json:"token"`
}
