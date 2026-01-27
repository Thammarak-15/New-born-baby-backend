package create

import (
	memberRepository "new-born-baby-backend/integration/repository/member"
	roleRepository "new-born-baby-backend/integration/repository/role"
)

type CreateService struct {
	MemberRepository *memberRepository.MemberRepository
	RoleRepository   *roleRepository.RoleRepository
}

func NewCreateService(
	memberRepository *memberRepository.MemberRepository,
	roleRepository *roleRepository.RoleRepository,
) *CreateService {
	return &CreateService{
		MemberRepository: memberRepository,
		RoleRepository:   roleRepository,
	}
}
