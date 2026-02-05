package create

import (
	"time"
)

type ResultModel struct {
	CasesUid     string     `json:"cases_uid"`
	MomUid       string     `json:"mom_uid"`
	Uid          string     `json:"uid"`
	Firstname    string     `json:"firstname"`
	Lastname     string     `json:"lastname"`
	Hn           string     `json:"hn"`
	DOTStr       string     `json:"dot_str"`
	Dot          *time.Time `json:"dot"`
	Weight       float64    `json:"weight"`
	Height       float64    `json:"height"`
	Sex          string     `json:"sex"`
	CreatedAt    *time.Time `json:"created_at,omitempty"`
	CreatedAtStr string     `json:"created_at_str,omitempty"`
}
