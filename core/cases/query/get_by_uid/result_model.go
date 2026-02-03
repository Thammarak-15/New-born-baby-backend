package get_by_uid

import "time"

type ResultModel struct {
	Uid          string     `json:"uid"`            // ID ของตัวเคสเอง
	PatientUid   string     `json:"patient_uid"`    // ID ของคุณแม่ (เจ้าของเคส)
	DOTBaby      *time.Time `json:"dot_baby"`       // วันเกิดเด็ก (แบบ Time object)
	DOTBabyStr   string     `json:"dot_baby_str"`   // วันเกิดเด็ก (แบบ String "YYYY-MM-DD")
	Status       string     `json:"status"`         // รหัสสถานะ (เช่น "ACT")
	StatusDesc   string     `json:"status_desc"`    // คำอธิบายสถานะ (เช่น "Active")
	CreatedAt    *time.Time `json:"created_at"`     // วันที่สร้างข้อมูล
	CreatedAtStr string     `json:"created_at_str"` // วันที่สร้างแบบข้อความอ่านง่าย
}
