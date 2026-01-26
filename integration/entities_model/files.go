package entitiesmodel

import uuid "github.com/satori/go.uuid"

type Files struct {
	Model
	CasesUid *uuid.UUID `json:"cases_uid"`
	IsTemp   bool       `json:"is_temp"`
}
