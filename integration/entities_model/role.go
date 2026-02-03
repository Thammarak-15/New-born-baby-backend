package entitiesmodel

type Role struct {
	Model
	Name   string `json:"name"`
	RoleId string `json:"role_id"` //1 = superadmin,2 = admin,3 = user
}
