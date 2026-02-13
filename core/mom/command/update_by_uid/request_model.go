package update_by_uid

type RequestModel struct {
	Hn          string `json:"hn"`
	NationalId  string `json:"national_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	MobilePhone string `json:"mobile_phone"`
	Email       string `json:"email"`
}
