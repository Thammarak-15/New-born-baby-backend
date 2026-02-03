package repository

import (
	casesRepo "new-born-baby-backend/integration/repository/cases"
	filesRepo "new-born-baby-backend/integration/repository/files"
	memberRepo "new-born-baby-backend/integration/repository/member"
	patientRepo "new-born-baby-backend/integration/repository/patient"
	roleRepo "new-born-baby-backend/integration/repository/role"
	verifyOTPRepo "new-born-baby-backend/integration/repository/verify_otp"
)

type Repository struct {
	CasesRepository     *casesRepo.CasesRepository
	FilesRepository     *filesRepo.FilesReposiory
	PatientRepository   *patientRepo.PatientRepository
	MemberRepository    *memberRepo.MemberRepository
	RoleRepository      *roleRepo.RoleRepository
	VerifyOTPRepository *verifyOTPRepo.VerifyOTPRepository
}

func New(
	casesRepository *casesRepo.CasesRepository,
	filesRepository *filesRepo.FilesReposiory,
	patientRepository *patientRepo.PatientRepository,
	memberRepository *memberRepo.MemberRepository,
	roleRepository *roleRepo.RoleRepository,
	verifyOTPRepository *verifyOTPRepo.VerifyOTPRepository,
) *Repository {
	return &Repository{
		CasesRepository:     casesRepository,
		FilesRepository:     filesRepository,
		PatientRepository:   patientRepository,
		MemberRepository:    memberRepository,
		RoleRepository:      roleRepository,
		VerifyOTPRepository: verifyOTPRepository,
	}
}
