package get_by_uid

import "time"

type ResultModel struct {
	CasesUid     string     `json:"cases_uid"`
	MomUid       string     `json:"mom_uid"`        // ID ของคุณแม่ (เจ้าของเคส)
	Status       string     `json:"status"`         // รหัสสถานะ (เช่น "ACT")
	StatusDesc   string     `json:"status_desc"`    // คำอธิบายสถานะ (เช่น "Active")
	CreatedAt    *time.Time `json:"created_at"`     // วันที่สร้างข้อมูล
	CreatedAtStr string     `json:"created_at_str"` // วันที่สร้างแบบข้อความอ่านง่าย
}
