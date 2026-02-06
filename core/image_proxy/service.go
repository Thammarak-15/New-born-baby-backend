package imageproxy

import (
	deleteFile "new-born-baby-backend/core/image_proxy/command/delete_file"
	saveFile "new-born-baby-backend/core/image_proxy/command/save_file"
	getByCasesUid "new-born-baby-backend/core/image_proxy/query/get_by_case_uid"
	getFile "new-born-baby-backend/core/image_proxy/query/get_file"
)

type ImageProxyService struct {
	SaveFile      *saveFile.SaveFileService
	GetFile       *getFile.GetFileService
	GetByCasesUid *getByCasesUid.GetByCaseUidService
	DeleteFile    *deleteFile.DeleteFileService
}

func NewImageProxyService(
	saveFile *saveFile.SaveFileService,
	getFile *getFile.GetFileService,
	getByCasesUid *getByCasesUid.GetByCaseUidService,
	deleteFile *deleteFile.DeleteFileService,
) *ImageProxyService {
	return &ImageProxyService{
		SaveFile:      saveFile,
		GetFile:       getFile,
		GetByCasesUid: getByCasesUid,
		DeleteFile:    deleteFile,
	}
}
