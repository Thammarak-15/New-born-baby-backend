package entitiesmodel

import uuid "github.com/satori/go.uuid"

type Files struct {
	Model
	FileId   string     `json:"file_id"`
	CasesUid *uuid.UUID `json:"cases_uid"`
	IsTemp   bool       `json:"is_temp"`
}
