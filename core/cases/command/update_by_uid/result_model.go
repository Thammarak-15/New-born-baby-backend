package update

import "time"

type ResultModel struct {
	Uid          string     `json:"uid"`            // ID ของเคส
	MomUid       string     `json:"mom_uid"`        // ID ของแม่
	DOTBabyStr   string     `json:"dot_baby_str"`   // วันเกิดเด็กที่แก้ไขแล้ว
	Status       string     `json:"status"`         // สถานะล่าสุด
	StatusDesc   string     `json:"status_desc"`    // คำอธิบายสถานะล่าสุด
	UpdatedAt    *time.Time `json:"updated_at"`     // เวลาที่แก้ไข
	UpdatedAtStr string     `json:"updated_at_str"` // เวลาที่แก้ไขแบบข้อความ
}
