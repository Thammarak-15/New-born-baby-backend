package list

import "time"

type ResultModel struct {
	Uid          string     `json:"uid"`
	Username     string     `json:"username"`
	Firstname    string     `json:"firstname"`
	Lastname     string     `json:"lastname"`
	Email        string     `json:"email"`
	Phone        string     `json:"phone"`
	RoleId       string     `json:"role_id"`
	IsActive     bool       `json:"is_active"`
	IsOneId      bool       `json:"is_one_id"`
	CreatedAt    *time.Time `json:"created_at"`
	CreatedAtStr string     `json:"created_at_str"`
}
