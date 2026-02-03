package list

type RequestModel struct {
	Search string `json:"search"`
	Name   string `json:"name"`
	RoleId string `json:"role_id"`
}
