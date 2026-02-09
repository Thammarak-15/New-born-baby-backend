package delete_by_uid

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	childrenRepository "new-born-baby-backend/integration/repository/children"
	filesRepository "new-born-baby-backend/integration/repository/files"
	memberRepository "new-born-baby-backend/integration/repository/member"
)

type DeleteByUidService struct {
	CasesRepository    *casesRepository.CasesRepository
	ChildrenRepository *childrenRepository.ChildrenRepository
	FilesRepository    *filesRepository.FilesRepository
	MemberRepository   *memberRepository.MemberRepository
}

func NewDeleteByUidService(
	casesRepository *casesRepository.CasesRepository,
	childrenRepository *childrenRepository.ChildrenRepository,
	filesRepository *filesRepository.FilesRepository,
	memberRepository *memberRepository.MemberRepository,
) *DeleteByUidService {
	return &DeleteByUidService{
		CasesRepository:    casesRepository,
		ChildrenRepository: childrenRepository,
		FilesRepository:    filesRepository,
		MemberRepository:   memberRepository,
	}
}
