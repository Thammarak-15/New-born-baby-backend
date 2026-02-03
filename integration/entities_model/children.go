package entitiesmodel

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type Children struct {
	Model
	CasesUid  *uuid.UUID `json:"cases_uid"`
	MomUid    *uuid.UUID `json:"mom_uid"`
	Firstname string     `json:"firstname"`
	Lastname  string     `json:"lastname"`
	Hn        string     `json:"hn"`
	DOT       *time.Time `json:"dot"`
	DOTStr    string     `json:"dot_str"`
	Weight    float64    `json:"weight"`
	Height    float64    `json:"height"`
	Sex       string     `json:"sex"`
}
