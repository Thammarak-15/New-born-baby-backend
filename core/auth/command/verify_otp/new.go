package verify_otp

import (
	memberRepository "new-born-baby-backend/integration/repository/member"
	verifyOTPRepository "new-born-baby-backend/integration/repository/verify_otp"
)

type VerifyOTPService struct {
	MemberRepository    *memberRepository.MemberRepository
	VerifyOTPRepository *verifyOTPRepository.VerifyOTPRepository
}

func NewVerifyOTPService(
	memberRepository *memberRepository.MemberRepository,
	verifyOTPRepository *verifyOTPRepository.VerifyOTPRepository,
) *VerifyOTPService {
	return &VerifyOTPService{
		MemberRepository:    memberRepository,
		VerifyOTPRepository: verifyOTPRepository,
	}
}
