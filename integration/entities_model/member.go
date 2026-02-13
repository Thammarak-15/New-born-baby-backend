package entitiesmodel

type Member struct {
	Model
	Username  string `json:"username"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	RoleId    string `json:"role_id"` // เลข 1, 2, 3
	IsActive  bool   `json:"is_active"`
	IsOneId   bool   `json:"is_one_id"`
	OneId     string `json:"one_id"`
}
