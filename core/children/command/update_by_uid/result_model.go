package update_by_uid

import "time"

type ResultModel struct {
	Uid          string     `json:"uid"`
	CasesUid     string     `json:"cases_uid"`
	MomUid       string     `json:"mom_uid"`
	FirstName    string     `json:"first_name"`
	LastName     string     `json:"last_name"`
	Hn           string     `json:"hn"`
	DOTStr       string     `json:"dot_str"`
	Weight       float64    `json:"weight"`
	Height       float64    `json:"height"`
	Sex          string     `json:"sex"`
	UpdatedAt    *time.Time `json:"updated_at"`
	UpdatedAtStr string     `json:"updated_at_str"`
}
