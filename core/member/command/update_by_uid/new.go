package update

import (
	memberRepository "new-born-baby-backend/integration/repository/member"
	roleRepository "new-born-baby-backend/integration/repository/role"
)

type UpdateByUidService struct {
	MemberRepository *memberRepository.MemberRepository
	RoleRepository   *roleRepository.RoleRepository
}

func NewUpdateByUidService(
	memberRepository *memberRepository.MemberRepository,
	roleRepository *roleRepository.RoleRepository,
) *UpdateByUidService {
	return &UpdateByUidService{
		MemberRepository: memberRepository,
		RoleRepository:   roleRepository,
	}
}
