package list

import "time"

type ResultModel struct {
	Uid          string     `json:"uid"`            // ID ของเคส
	PatientUid   string     `json:"patient_uid"`    // ID ของแม่
	DOTBabyStr   string     `json:"dot_baby_str"`   // วันเกิดเด็ก (ส่งเป็น String ให้หน้าบ้านใช้ง่าย)
	Status       string     `json:"status"`         // รหัสสถานะ
	StatusDesc   string     `json:"status_desc"`    // คำอธิบายสถานะ
	CreatedAt    *time.Time `json:"created_at"`     // เวลาที่สร้าง
	CreatedAtStr string     `json:"created_at_str"` // เวลาที่สร้างแบบข้อความ
}
