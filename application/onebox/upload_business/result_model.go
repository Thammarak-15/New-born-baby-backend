package upload_business

type ResultModel struct {
	Status          string `json:"status"`
	TransactionCode string `json:"transaction_code"`
	Data            []Data `json:"data"`
}

type Data struct {
	BusinessName     string       `json:"business_name"`
	CreDtm           string       `json:"cre_dtm"`
	FileName         string       `json:"file_name"`
	FileId           string       `json:"file_id"`
	FileSize         int          `json:"file_size"`
	Status           string       `json:"status"`
	Link             string       `json:"link"`
	FilePath         string       `json:"file_path"`
	PermissionResult []Permission `json:"permission_result"`
}

type Permission struct {
	Id      string `json:"id"`
	Message string `json:"message"`
	Type    string `json:"type"`
}
