package repository

import (
	casesRepo "new-born-baby-backend/integration/repository/cases"
	filesRepo "new-born-baby-backend/integration/repository/files"
	memberRepo "new-born-baby-backend/integration/repository/member"
	momRepo "new-born-baby-backend/integration/repository/mom"
	roleRepo "new-born-baby-backend/integration/repository/role"
	verifyOTPRepo "new-born-baby-backend/integration/repository/verify_otp"
)

type Repository struct {
	CasesRepository     *casesRepo.CasesRepository
	FilesRepository     *filesRepo.FilesReposiory
	MomRepository       *momRepo.MomRepository
	MemberRepository    *memberRepo.MemberRepository
	RoleRepository      *roleRepo.RoleRepository
	VerifyOTPRepository *verifyOTPRepo.VerifyOTPRepository
}

func New(
	casesRepository *casesRepo.CasesRepository,
	filesRepository *filesRepo.FilesReposiory,
	momRepository *momRepo.MomRepository,
	memberRepository *memberRepo.MemberRepository,
	roleRepository *roleRepo.RoleRepository,
	verifyOTPRepository *verifyOTPRepo.VerifyOTPRepository,
) *Repository {
	return &Repository{
		CasesRepository:     casesRepository,
		FilesRepository:     filesRepository,
		MomRepository:       momRepository,
		MemberRepository:    memberRepository,
		RoleRepository:      roleRepository,
		VerifyOTPRepository: verifyOTPRepository,
	}
}
