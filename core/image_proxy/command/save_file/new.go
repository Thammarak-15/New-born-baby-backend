package savefile

import (
	filesRepo "new-born-baby-backend/integration/repository/files"
)

type SaveFileService struct {
	FilesRepository *filesRepo.FilesRepository
}

func NewSaveFileService(
	filesRepository *filesRepo.FilesRepository,
) *SaveFileService {
	return &SaveFileService{
		FilesRepository: filesRepository,
	}
}
