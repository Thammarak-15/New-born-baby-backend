package downloadfile

type RequestModel struct {
	FileID    string `json:"file_id"`
	AccountID string `json:"account_id"`
}

type Service struct {
	Url   string
	Token string
}
