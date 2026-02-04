package update

type RequestModel struct {
	DOTBaby        string `json:"dot_baby"` // กรณีระบุวันเกิดเด็กผิด
	Status         string `json:"status"`   // เปลี่ยนสถานะเคส
	StatusDesc     string `json:"status_desc"`
	ExpireDate     string `json:"expire_date"`      // วันหมดอายุเคส
	ExpireDateStr  string `json:"expire_date_str"`  // วันหมดอายุในรูปแบบ "YYYY-MM-DD"
	ExpireDateType string `json:"expire_date_type"` // 3m 6m 1y no_expire
}
