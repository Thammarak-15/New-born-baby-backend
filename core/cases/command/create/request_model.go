package create

import uuid "github.com/satori/go.uuid"

type RequestModel struct {
	PatientUid uuid.UUID `json:"patient_uid"`  // ต้องระบุว่าเคสนี้เป็นของคุณแม่คนไหน
	DOTBabyStr string    `json:"dot_baby_str"` // รับวันเกิดเด็กเป็น String เช่น "2026-01-29"
	Status     string    `json:"status"`
	StatusDesc string    `json:"status_desc"`
	FileUids   []string  `json:"file_uids"` // เพิ่ม Array สำหรับรับ UIDs ของไฟล์ที่เกี่ยวข้อง
}
