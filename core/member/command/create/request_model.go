package create

type RequestModel struct {
	Username  string `json:"username"`
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	RoleId    string `json:"role_id"`   // เผื่อใส่มาเอง
	IsActive  string `json:"is_active"` // y or n
	IsOneId   string `json:"is_one_id"` // y or n
	AedUid    string `json:"aed_uid"`
}
