package create

import "time"

type ResultModel struct {
	CasesUid     string     `json:"cases_uid"`
	MomUid       string     `json:"mom_uid"`
	Status       string     `json:"status"`
	StatusDesc   string     `json:"status_desc"`
	CreatedAt    *time.Time `json:"created_at"`
	CreatedAtStr string     `json:"created_at_str"`
	Childrens    []Children `json:"childrens"`
	FileUids     []string   `json:"file_uids"`
}
