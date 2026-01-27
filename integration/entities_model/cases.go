package entitiesmodel

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type Cases struct {
	Model
	PatientUid *uuid.UUID `json:"patient_uid"`
	DOTBaby    *time.Time `json:"dot_baby"`
	DOTBabyStr string     `json:"dot_baby_str"`
	Status     string     `json:"status"`
	StatusDesc string     `json:"status_desc"`
}
