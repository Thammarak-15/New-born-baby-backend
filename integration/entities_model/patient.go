package entitiesmodel

type Patient struct {
	Model
	Hn          string `json:"hn"`
	NationalId  string `json:"national_id"`
	Firstname   string `json:"firstname"`
	Lastname    string `json:"lastname"`
	MobilePhone string `json:"mobile_phone"`
	Email       string `json:"email"`
}
