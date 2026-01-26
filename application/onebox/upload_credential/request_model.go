package upload_credential

import "mime/multipart"

type RequestModel struct {
	File            *multipart.FileHeader `json:"file"`
	AccountId       string                `json:"account_id"`
	BizId           string                `json:"biz_id"`
	FolderPath      string                `json:"folder_path"`
	UrlDownloads    string                `json:"url_downloads"`
	NotCheckStorage string                `json:"not_check_storage"`
}

type Service struct {
	Url   string `json:"url"`
	Token string `json:"token"`
}
