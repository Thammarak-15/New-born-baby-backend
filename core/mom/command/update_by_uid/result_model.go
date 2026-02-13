package update_by_uid

import "time"

type ResultModel struct {
	Uid          string     `json:"uid"`
	Hn           string     `json:"hn"`
	NationalId   string     `json:"national_id"`
	FirstName    string     `json:"first_name"`
	LastName     string     `json:"last_name"`
	MobilePhone  string     `json:"mobile_phone"`
	Email        string     `json:"email"`
	UpdatedAt    *time.Time `json:"updated_at,omitempty"`
	UpdatedAtStr string     `json:"updated_at_str,omitempty"`
}
