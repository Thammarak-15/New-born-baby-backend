package repository

import (
	casesRepo "new-born-baby-backend/integration/repository/cases"
	childrenRepo "new-born-baby-backend/integration/repository/children"
	filesRepo "new-born-baby-backend/integration/repository/files"
	memberRepo "new-born-baby-backend/integration/repository/member"
	momRepo "new-born-baby-backend/integration/repository/mom"
	roleRepo "new-born-baby-backend/integration/repository/role"
	verifyOTPRepo "new-born-baby-backend/integration/repository/verify_otp"
)

type Repository struct {
	CasesRepository     *casesRepo.CasesRepository
	FilesRepository     *filesRepo.FilesRepository
	MomRepository       *momRepo.MomRepository
	MemberRepository    *memberRepo.MemberRepository
	RoleRepository      *roleRepo.RoleRepository
	VerifyOTPRepository *verifyOTPRepo.VerifyOTPRepository
	ChildrenRepository  *childrenRepo.ChildrenRepository
}

func New(
	casesRepository *casesRepo.CasesRepository,
	filesRepository *filesRepo.FilesRepository,
	momRepository *momRepo.MomRepository,
	memberRepository *memberRepo.MemberRepository,
	roleRepository *roleRepo.RoleRepository,
	verifyOTPRepository *verifyOTPRepo.VerifyOTPRepository,
	childrenRepository *childrenRepo.ChildrenRepository,
) *Repository {
	return &Repository{
		CasesRepository:     casesRepository,
		FilesRepository:     filesRepository,
		MomRepository:       momRepository,
		MemberRepository:    memberRepository,
		RoleRepository:      roleRepository,
		VerifyOTPRepository: verifyOTPRepository,
		ChildrenRepository:  childrenRepository,
	}
}
