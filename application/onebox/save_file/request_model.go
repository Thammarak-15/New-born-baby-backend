package savefile

type RequestModel struct {
	AccountId       string `json:"account_id"`
	FileName        string `json:"fileName"`
	FileExtension   string `json:"fileExtension"`
	Base64          string `json:"base64"`
	FolderId        string `json:"folder_id"`
	HeaderInfo      string `json:"header_info"`
	NotCheckStorage string `json:"not_check_storage"`
}

type Service struct {
	Url   string `json:"url"`
	Token string `json:"token"`
}
