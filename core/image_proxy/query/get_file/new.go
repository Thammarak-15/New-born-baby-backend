package getfile

import (
	filesRepo "new-born-baby-backend/integration/repository/files"
)

type GetFileService struct {
	FilesRepository *filesRepo.FilesRepository
}

func NewGetFileService(
	filesRepository *filesRepo.FilesRepository,
) *GetFileService {
	return &GetFileService{
		FilesRepository: filesRepository,
	}
}
