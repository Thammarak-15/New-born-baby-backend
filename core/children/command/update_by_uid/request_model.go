package update_by_uid

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type RequestModel struct {
	CasesUid  *uuid.UUID `json:"cases_uid"`
	MomUid    *uuid.UUID `json:"mom_uid"`
	Firstname string     `json:"firstname"`
	Lastname  string     `json:"lastname"`
	Hn        string     `json:"hn"`
	DOT       *time.Time `json:"dot"`
	Weight    float64    `json:"weight"`
	Height    float64    `json:"height"`
	Sex       string     `json:"sex"`
}
