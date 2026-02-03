package list

import (
	memberRepository "new-born-baby-backend/integration/repository/member"
	roleRepository "new-born-baby-backend/integration/repository/role"
)

type ListService struct {
	MemberRepository *memberRepository.MemberRepository
	RoleRepository   *roleRepository.RoleRepository
}

func NewListService(
	memberRepository *memberRepository.MemberRepository,
	roleRepository *roleRepository.RoleRepository,
) *ListService {
	return &ListService{
		MemberRepository: memberRepository,
		RoleRepository:   roleRepository,
	}
}
