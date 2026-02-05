package update

import (
	"time"
)

type ResultModel struct {
	Uid            string     `json:"uid"`              // ID ของเคส
	MomUid         string     `json:"mom_uid"`          // ID ของแม่
	Status         string     `json:"status"`           // สถานะล่าสุด
	StatusDesc     string     `json:"status_desc"`      // คำอธิบายสถานะล่าสุด
	ExpireDateType string     `json:"expire_date_type"` // 3m 6m 1y no_expire
	ExpireDate     *time.Time `json:"expire_date"`
	ExpireDateStr  string     `json:"expire_date_str"`
	Remark         string     `json:"remark"`
	ApproveAt      *time.Time `json:"approve_at"`
	ApproveStr     string     `json:"approve_str"`
	ApproveBy      string     `json:"approve_by"`
	CreatedBy      string     `json:"created_by"`
	UpdatedAt      *time.Time `json:"updated_at"`     // เวลาที่แก้ไข
	UpdatedAtStr   string     `json:"updated_at_str"` // เวลาที่แก้ไขแบบข้อความ

}
