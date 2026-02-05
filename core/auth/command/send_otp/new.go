package send_otp

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	momRepository "new-born-baby-backend/integration/repository/mom"
	verifyOTPRepository "new-born-baby-backend/integration/repository/verify_otp"
)

type SendOTPService struct {
	CasesRepository     *casesRepository.CasesRepository
	MomRepository       *momRepository.MomRepository
	VerifyOTPRepository *verifyOTPRepository.VerifyOTPRepository
}

func NewSendOTPService(
	casesRepository *casesRepository.CasesRepository,
	memberRepository *momRepository.MomRepository,
	verifyOTPRepository *verifyOTPRepository.VerifyOTPRepository,
) *SendOTPService {
	return &SendOTPService{
		CasesRepository:     casesRepository,
		MomRepository:       memberRepository,
		VerifyOTPRepository: verifyOTPRepository,
	}
}
