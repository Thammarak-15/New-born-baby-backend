package get_by_uid

import (
	memberRepository "new-born-baby-backend/integration/repository/member"
	roleRepository "new-born-baby-backend/integration/repository/role"
)

type GetByUidService struct {
	MemberRepository *memberRepository.MemberRepository
	RoleRepository   *roleRepository.RoleRepository
}

func NewGetByUidService(
	memberRepository *memberRepository.MemberRepository,
	roleRepository *roleRepository.RoleRepository,
) *GetByUidService {
	return &GetByUidService{
		MemberRepository: memberRepository,
		RoleRepository:   roleRepository,
	}
}
