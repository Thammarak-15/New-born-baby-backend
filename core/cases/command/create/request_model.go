package create

import uuid "github.com/satori/go.uuid"

type RequestModel struct {
	MomUid     uuid.UUID `json:"mom_uid"`
	DOTBaby    string    `json:"dot_baby"`
	Status     string    `json:"status"`
	StatusDesc string    `json:"status_desc"`
	FileUids   []string  `json:"file_uids"`
}
