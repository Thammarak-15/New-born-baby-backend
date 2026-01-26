package savefile

import "mime/multipart"

type RequestModel struct {
	File *multipart.FileHeader `json:"file"`
}
