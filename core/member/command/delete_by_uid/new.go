package delete_by_uid

import (
	memberRepository "new-born-baby-backend/integration/repository/member"
)

type DeleteByUidService struct {
	MemberRepository *memberRepository.MemberRepository
}

func NewDeleteByUidService(
	memberRepository *memberRepository.MemberRepository,
) *DeleteByUidService {
	return &DeleteByUidService{
		MemberRepository: memberRepository,
	}
}
