package update

type RequestModel struct {
	DOTBaby    string `json:"dot_baby"`    // กรณีระบุวันเกิดเด็กผิด
	Status     string `json:"status"`      // เปลี่ยนสถานะเคส
	StatusDesc string `json:"status_desc"` // อัปเดตรายละเอียดเพิ่มเติม
}
