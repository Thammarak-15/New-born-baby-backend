package create

import (
	"time"
)

type ResultModel struct {
	Uid          string     `json:"uid"`
	CasesUid     string     `json:"cases_uid"`
	MomUid       string     `json:"mom_uid"`
	FirstName    string     `json:"first_name"`
	LastName     string     `json:"last_name"`
	Hn           string     `json:"hn"`
	DOTStr       string     `json:"dot_str"`
	Dot          *time.Time `json:"dot"`
	Weight       float64    `json:"weight"`
	Height       float64    `json:"height"`
	Sex          string     `json:"sex"`
	CreatedAt    *time.Time `json:"created_at,omitempty"`
	CreatedAtStr string     `json:"created_at_str,omitempty"`
}
