package getbycaseuid

type ResultModel struct {
	Firstname   string  `json:"firstname"`
	Lastname    string  `json:"lastname"`
	Hn          string  `json:"hn"`
	MobilePhone string  `json:"mobile_phone"`
	UploadAt    string  `json:"upload_at"`
	Email       string  `json:"email"`
	Images      []Image `json:"images"`
}
type Image struct {
	Url string `json:"url"`
}
