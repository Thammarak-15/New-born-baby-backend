package entitiesmodel

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type Cases struct {
	Model
	PatientUid *uuid.UUID `json:"patient_uid"`
	Status     string     `json:"status"`
	StatusDesc string     `json:"status_desc"`
	ApproveAt  *time.Time `json:"approve_at"`
	ApproveStr string     `json:"approve_str"`
	ApproveBy  *uuid.UUID `json:"approve_by"`
}
