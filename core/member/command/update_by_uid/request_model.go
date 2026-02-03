package update

type RequestModel struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	RoleId    string `json:"role_id"`
	IsActive  string `json:"is_active"` // y or n
	IsOneId   string `json:"is_one_id"` // y or n
}
