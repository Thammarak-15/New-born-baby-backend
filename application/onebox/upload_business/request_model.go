package upload_business

import "mime/multipart"

type RequestModel struct {
	File              *multipart.FileHeader `json:"file"`
	OneIdUserId       string                `json:"oneid_user_id"`
	BizId             string                `json:"biz_id"`
	FolderPath        string                `json:"folder_path"`
	PermissionType    string                `json:"permission_type"`
	PermissionSetting []string              `json:"permission_setting"`
	Permission        string                `json:"permission"`
	NotCheckStorage   string                `json:"not_check_storage"`
}

type Service struct {
	Url   string `json:"url"`
	Token string `json:"token"`
}
