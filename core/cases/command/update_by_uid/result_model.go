package update

import (
	"time"
)

type ResultModel struct {
	CasesUid       string     `json:"cases_uid"`
	MomUid         string     `json:"mom_uid"`          // ID ของแม่
	Status         string     `json:"status"`           // สถานะล่าสุด
	StatusDesc     string     `json:"status_desc"`      // คำอธิบายสถานะล่าสุด
	ExpireDateType string     `json:"expire_date_type"` // 3m 6m 1y no_expire
	ExpireDate     *time.Time `json:"expire_date"`
	ExpireDateStr  string     `json:"expire_date_str"`
	Remark         string     `json:"remark"`
	ApproveAt      *time.Time `json:"approve_at"`
	ApproveAtStr   string     `json:"approve_at_str"`
	UpdatedAt      *time.Time `json:"updated_at"`     // เวลาที่แก้ไข
	UpdatedAtStr   string     `json:"updated_at_str"` // เวลาที่แก้ไขแบบข้อความ

}
