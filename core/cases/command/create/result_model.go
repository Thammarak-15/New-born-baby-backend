package create

import "time"

type ResultModel struct {
	Uid          string     `json:"uid"`
	MomUid       string     `json:"mom_uid"`
	DOTBaby      *time.Time `json:"dot_baby"`
	DOTBabyStr   string     `json:"dot_baby_str"`
	Status       string     `json:"status"`
	StatusDesc   string     `json:"status_desc"`
	CreatedAt    *time.Time `json:"created_at"`
	CreatedAtStr string     `json:"created_at_str"`
}
