package login

type RequestModel struct {
	Username     string `json:"username"`
	Password     string `json:"password"`
	IsRememberMe bool   `json:"is_remember_me"`
}
