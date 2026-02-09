package get_by_uid

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	childrenRepository "new-born-baby-backend/integration/repository/children"
	filesRepository "new-born-baby-backend/integration/repository/files"
	memberRepository "new-born-baby-backend/integration/repository/member"
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type GetByUidService struct {
	CasesRepository    *casesRepository.CasesRepository
	ChildrenRepository *childrenRepository.ChildrenRepository
	FilesRepository    *filesRepository.FilesRepository
	MomRepository      *momRepository.MomRepository
	MemberRepository   *memberRepository.MemberRepository
}

func NewGetByUidService(
	casesRepository *casesRepository.CasesRepository,
	childrenRepository *childrenRepository.ChildrenRepository,
	filesRepository *filesRepository.FilesRepository,
	momRepository *momRepository.MomRepository,
	memberRepository *memberRepository.MemberRepository,
) *GetByUidService {
	return &GetByUidService{
		CasesRepository:    casesRepository,
		ChildrenRepository: childrenRepository,
		FilesRepository:    filesRepository,
		MomRepository:      momRepository,
		MemberRepository:   memberRepository,
	}
}
