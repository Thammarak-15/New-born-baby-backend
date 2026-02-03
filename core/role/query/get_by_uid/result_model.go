package get_by_uid

type ResultModel struct {
	Uid    string `json:"uid"`
	Name   string `json:"name"`
	RoleId string `json:"role_id"`
}
