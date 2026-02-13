package update

type RequestModel struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	RoleId    string `json:"role_id"`
	IsActive  string `json:"is_active"` // y or n
	IsOneId   string `json:"is_one_id"` // y or n
}
