package update_by_uid

import "time"

type ResultModel struct {
	Firstname    string     `json:"firstname"`
	Lastname     string     `json:"lastname"`
	Hn           string     `json:"hn"`
	DOTStr       string     `json:"dot_str"`
	Weight       float64    `json:"weight"`
	Height       float64    `json:"height"`
	Sex          string     `json:"sex"`
	UpdatedAt    *time.Time `json:"updated_at"`
	UpdatedAtStr string     `json:"updated_at_str"`
}
