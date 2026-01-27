package login

import (
	memberRepository "new-born-baby-backend/integration/repository/member"
)

type LoginService struct {
	MemberRepository *memberRepository.MemberRepository
}

func NewLoginService(
	memberRepository *memberRepository.MemberRepository,
) *LoginService {
	return &LoginService{
		MemberRepository: memberRepository,
	}
}
