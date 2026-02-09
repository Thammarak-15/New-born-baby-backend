package deletefile

import (
	fileRepo "new-born-baby-backend/integration/repository/files"
	memberRepository "new-born-baby-backend/integration/repository/member"
)

type DeleteFileService struct {
	FileRepository   *fileRepo.FilesRepository
	MemberRepository *memberRepository.MemberRepository
}

func NewDeleteFileService(fileRepository *fileRepo.FilesRepository, memberRepository *memberRepository.MemberRepository) *DeleteFileService {
	return &DeleteFileService{
		FileRepository:   fileRepository,
		MemberRepository: memberRepository,
	}
}
