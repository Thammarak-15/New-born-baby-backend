package me

import (
	memberRepository "new-born-baby-backend/integration/repository/member"
)

type GetCurrentUserService struct {
	MemberRepository *memberRepository.MemberRepository
}

func NewGetCurrentUserService(
	memberRepository *memberRepository.MemberRepository,
) *GetCurrentUserService {
	return &GetCurrentUserService{
		MemberRepository: memberRepository,
	}
}
