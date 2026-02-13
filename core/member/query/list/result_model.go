package list

import "time"

type ResultModel struct {
	Uid          string     `json:"uid"`
	Username     string     `json:"username"`
	FirstName    string     `json:"first_name"`
	LastName     string     `json:"last_name"`
	Email        string     `json:"email"`
	Phone        string     `json:"phone"`
	RoleId       string     `json:"role_id"`
	IsActive     bool       `json:"is_active"`
	IsOneId      bool       `json:"is_one_id"`
	CreatedAt    *time.Time `json:"created_at"`
	CreatedAtStr string     `json:"created_at_str"`
}
