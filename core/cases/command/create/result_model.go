package create

import "time"

type ResultModel struct {
	Uid          string     `json:"uid"`            // ID ของเคสที่เพิ่งสร้าง
	PatientUid   string     `json:"patient_uid"`    // ID ของคุณแม่ที่เคสนี้ไปผูกอยู่
	DOTBaby      *time.Time `json:"dot_baby"`       // วันเกิดเด็กแบบก้อนเวลา
	DOTBabyStr   string     `json:"dot_baby_str"`   // วันเกิดเด็กแบบข้อความ (อ่านง่าย)
	Status       string     `json:"status"`         // รหัสสถานะ
	StatusDesc   string     `json:"status_desc"`    // คำอธิบายสถานะ
	CreatedAt    *time.Time `json:"created_at"`     // วันที่สร้างข้อมูล
	CreatedAtStr string     `json:"created_at_str"` // วันที่สร้างข้อมูลแบบข้อความ
}
