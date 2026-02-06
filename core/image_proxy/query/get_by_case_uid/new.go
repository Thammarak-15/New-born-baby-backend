package getbycaseuid

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	childrenRepository "new-born-baby-backend/integration/repository/children"
	filesRepository "new-born-baby-backend/integration/repository/files"
	memberRepository "new-born-baby-backend/integration/repository/member"
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type GetByCaseUidService struct {
	CasesRepository    *casesRepository.CasesRepository
	ChildrenRepository *childrenRepository.ChildrenRepository
	FilesRepository    *filesRepository.FilesRepository
	MomRepository      *momRepository.MomRepository
	MemberRepository   *memberRepository.MemberRepository
}

func NewGetByCaseUidService(
	casesRepository *casesRepository.CasesRepository,
	childrenRepository *childrenRepository.ChildrenRepository,
	filesRepository *filesRepository.FilesRepository,
	momRepository *momRepository.MomRepository,
	memberRepository *memberRepository.MemberRepository,
) *GetByCaseUidService {
	return &GetByCaseUidService{
		CasesRepository:    casesRepository,
		ChildrenRepository: childrenRepository,
		FilesRepository:    filesRepository,
		MomRepository:      momRepository,
		MemberRepository:   memberRepository,
	}
}
