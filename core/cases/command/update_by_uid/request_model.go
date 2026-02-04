package update

type RequestModel struct {
	Status     string `json:"status"`      // เปลี่ยนสถานะเคส
	StatusDesc string `json:"status_desc"` // อัปเดตรายละเอียดเพิ่มเติม
}
