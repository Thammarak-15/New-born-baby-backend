package savefile

import (
	filesRepo "new-born-baby-backend/integration/repository/files"
)

type SaveFileService struct {
	FilesRepository *filesRepo.FilesReposiory
}

func NewSaveFileService(
	filesRepository *filesRepo.FilesReposiory,
) *SaveFileService {
	return &SaveFileService{
		FilesRepository: filesRepository,
	}
}
