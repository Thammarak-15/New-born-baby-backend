package getbycaseuid

type ResultModel struct {
	Firstname   string  `json:"firstname"`
	Lastname    string  `json:"lastname"`
	Hn          string  `json:"hn"`
	NationalId  string  `json:"national_id"`
	MobilePhone string  `json:"mobile_phone"`
	CreatedAt   string  `json:"created_at"`
	CreatedBy   string  `json:"created_by"`
	ApproveBy   string  `json:"approve_by"`
	UploadAt    string  `json:"upload_at"`
	Email       string  `json:"email"`
	Babys       []Baby  `json:"babys"`
	Images      []Image `json:"images"`
	Videos      []Video `json:"videos"`
}

type Image struct {
	Url string `json:"url"`
}

type Video struct {
	Url string `json:"url"`
}

type Baby struct {
	Uid string `json:"uid"`
}
