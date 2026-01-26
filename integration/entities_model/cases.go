package entitiesmodel

import uuid "github.com/satori/go.uuid"

type Cases struct {
	Model
	PatientUid *uuid.UUID `json:"patient_uid"`
	Status     string     `json:"status"`
	StatusDesc string     `json:"status_desc"`
}
