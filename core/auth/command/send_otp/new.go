package send_otp

import (
	MomRepository "new-born-baby-backend/integration/repository/mom"
	verifyOTPRepository "new-born-baby-backend/integration/repository/verify_otp"
)

type SendOTPService struct {
	MomRepository       *MomRepository.MomRepository
	VerifyOTPRepository *verifyOTPRepository.VerifyOTPRepository
}

func NewSendOTPService(
	memberRepository *MomRepository.MomRepository,
	verifyOTPRepository *verifyOTPRepository.VerifyOTPRepository,
) *SendOTPService {
	return &SendOTPService{
		MomRepository:       memberRepository,
		VerifyOTPRepository: verifyOTPRepository,
	}
}
