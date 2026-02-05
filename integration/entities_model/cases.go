package entitiesmodel

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type Cases struct {
	Model
	MomUid         *uuid.UUID `json:"mom_uid"`
	Status         string     `json:"status"`           // Processing Approve Decline
	StatusDesc     string     `json:"status_desc"`      // รอดำเนินการ อนุมัติ ไม่อนุมัติ
	ExpireDateType string     `json:"expire_date_type"` // 3m 6m 1y no_expire
	ExpireDate     *time.Time `json:"expire_date"`
	ExpireDateStr  string     `json:"expire_date_str"`
	Remark         string     `json:"remark"`
	ApproveAt      *time.Time `json:"approve_at"`
	ApproveAtStr   string     `json:"approve_at_str"`
	ApproveBy      *uuid.UUID `json:"approve_by"`
	CreatedBy      *uuid.UUID `json:"created_by"`
}
