package logout

import (
	memberRepository "new-born-baby-backend/integration/repository/member"
)

type LogoutService struct {
	MemberRepository *memberRepository.MemberRepository
}

func NewLogoutService(
	memberRepository *memberRepository.MemberRepository,
) *LogoutService {
	return &LogoutService{
		MemberRepository: memberRepository,
	}
}
