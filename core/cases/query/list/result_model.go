package list

import "time"

type ResultModel struct {
	CasesUid     string     `json:"cases_uid"`
	MomUid       string     `json:"mom_uid"`
	Hn           string     `json:"hn"`
	NationalId   string     `json:"national_id"`
	FirstName    string     `json:"first_name"`
	LastName     string     `json:"last_name"`
	FullName     string     `json:"full_name"`
	MobilePhone  string     `json:"mobile_phone"`
	Email        string     `json:"email"`
	DOTBaby      string     `json:"dot_baby"`
	IsExpire     bool       `json:"is_expire"`
	Status       string     `json:"status"`
	StatusDesc   string     `json:"status_desc"`
	CreatedBy    string     `json:"created_by"`
	ApproveBy    string     `json:"approve_by"`
	CreatedAt    *time.Time `json:"created_at"`     // เวลาที่สร้าง
	CreatedAtStr string     `json:"created_at_str"` // เวลาที่สร้างแบบข้อความ
}
