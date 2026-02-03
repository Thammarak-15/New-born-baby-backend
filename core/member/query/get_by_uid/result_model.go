package get_by_uid

type ResultModel struct {
	Uid       string `json:"uid"`
	Username  string `json:"username"`
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	RoleId    string `json:"role_id"`
	IsActive  bool   `json:"is_active"`
	IsOneId   bool   `json:"is_one_id"`
}
