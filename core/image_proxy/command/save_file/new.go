package savefile

import (
	filesRepo "new-born-baby-backend/integration/repository/files"
	memberRepository "new-born-baby-backend/integration/repository/member"
)

type SaveFileService struct {
	FilesRepository  *filesRepo.FilesRepository
	MemberRepository *memberRepository.MemberRepository
}

func NewSaveFileService(
	filesRepository *filesRepo.FilesRepository,
	memberRepository *memberRepository.MemberRepository,
) *SaveFileService {
	return &SaveFileService{
		FilesRepository:  filesRepository,
		MemberRepository: memberRepository,
	}
}
