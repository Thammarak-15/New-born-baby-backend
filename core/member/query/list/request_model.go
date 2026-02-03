package list

type RequestModel struct {
	Search    string `json:"search"`
	Username  string `json:"username"`
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	RoleId    string `json:"role_id"`
	IsActive  string `json:"is_active"` // (all or null) or y or n
}
