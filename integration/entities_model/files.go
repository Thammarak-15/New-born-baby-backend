package entitiesmodel

import uuid "github.com/satori/go.uuid"

type Files struct {
	Model
	FileId   string     `json:"file_id"`
	CasesUid *uuid.UUID `json:"cases_uid"`
	Type     string     `json:"type"` // video image
	IsTemp   bool       `json:"is_temp"`
}
