package imageproxy

import (
	saveFile "new-born-baby-backend/core/image_proxy/command/save_file"
	getByCasesUid "new-born-baby-backend/core/image_proxy/query/get_by_case_uid"
	getFile "new-born-baby-backend/core/image_proxy/query/get_file"
)

type ImageProxyService struct {
	SaveFile      *saveFile.SaveFileService
	GetFile       *getFile.GetFileService
	GetByCasesUid *getByCasesUid.GetByCaseUidService
}

func NewImageProxyService(
	saveFile *saveFile.SaveFileService,
	getFile *getFile.GetFileService,
	getByCasesUid *getByCasesUid.GetByCaseUidService,
) *ImageProxyService {
	return &ImageProxyService{
		SaveFile:      saveFile,
		GetFile:       getFile,
		GetByCasesUid: getByCasesUid,
	}
}
