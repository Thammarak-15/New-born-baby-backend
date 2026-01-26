package getfile

import (
	filesRepo "new-born-baby-backend/integration/repository/files"
)

type GetFileService struct {
	FilesRepository *filesRepo.FilesReposiory
}

func NewGetFileService(
	filesRepository *filesRepo.FilesReposiory,
) *GetFileService {
	return &GetFileService{
		FilesRepository: filesRepository,
	}
}
