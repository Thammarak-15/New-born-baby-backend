package create

type RequestModel struct {
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	RoleId    string `json:"role_id"`   // เผื่อใส่มาเอง
	IsActive  string `json:"is_active"` // y or n
	IsOneId   string `json:"is_one_id"` // y or n
	AedUid    string `json:"aed_uid"`
}
