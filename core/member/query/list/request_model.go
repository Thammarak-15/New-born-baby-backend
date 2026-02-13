package list

type RequestModel struct {
	Search    string `json:"search"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	RoleId    string `json:"role_id"`
	IsActive  string `json:"is_active"` // (all or null) or y or n
}
