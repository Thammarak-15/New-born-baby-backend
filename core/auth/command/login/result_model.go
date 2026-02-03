package login

type ResultModel struct {
	Uid         string `json:"uid"`
	Username    string `json:"username"`
	Firstname   string `json:"firstname"`
	Lastname    string `json:"lastname"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	RoleId      string `json:"role_id"`
	AccessToken string `json:"access_token"`
}
