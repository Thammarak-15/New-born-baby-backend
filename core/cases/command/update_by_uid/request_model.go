package update

type RequestModel struct {
	DOTBabyStr string `json:"dot_baby_str"` // กรณีระบุวันเกิดเด็กผิด
	Status     string `json:"status"`       // เปลี่ยนสถานะเคส
	StatusDesc string `json:"status_desc"`  // อัปเดตรายละเอียดเพิ่มเติม
}
