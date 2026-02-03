package update_by_uid

type RequestModel struct {
	Hn          string `json:"hn" validate:"required"`
	NationalId  string `json:"national_id" validate:"required,len=13"`
	Firstname   string `json:"firstname" validate:"required"`
	Lastname    string `json:"lastname" validate:"required"`
	MobilePhone string `json:"mobile_phone" validate:"required"`
	Email       string `json:"email" validate:"email"`
}
