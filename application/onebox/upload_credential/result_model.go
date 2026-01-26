package upload_credential

type ResultModel struct {
	Status          string `json:"status"`
	Message         string `json:"message"`
	TransactionCode string `json:"transaction_code"`
	Data            Data   `json:"data"`
}

type Data struct {
	CreDtm   string `json:"cre_dtm"`
	FileName string `json:"file_name"`
	Id       string `json:"id"`
	Sizefile string `json:"size_file"`
	Status   string `json:"status"`
	Link     string `json:"link"`
}
