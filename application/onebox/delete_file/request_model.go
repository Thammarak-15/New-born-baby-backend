package deletefile

type RequestModel struct {
	BizId    string `json:"biz_id"`
	OneId    string `json:"one_id"`
	DataId   string `json:"data_id"`
	DataType string `json:"data_type"`
}

type Service struct {
	Url   string `json:"url"`
	Token string `json:"token"`
}
