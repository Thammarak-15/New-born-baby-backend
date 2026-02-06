package deletefile

import (
	fileRepo "new-born-baby-backend/integration/repository/files"
	memberRepository "new-born-baby-backend/integration/repository/member"
)

type DeleteFileService struct {
	FileRepository   *fileRepo.FilesReposiory
	MemberRepository *memberRepository.MemberRepository
}

func NewDeleteFileService(fileRepository *fileRepo.FilesReposiory, memberRepository *memberRepository.MemberRepository) *DeleteFileService {
	return &DeleteFileService{
		FileRepository:   fileRepository,
		MemberRepository: memberRepository,
	}
}
