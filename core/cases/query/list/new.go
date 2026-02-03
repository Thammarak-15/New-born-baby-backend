package list

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
)

type ListCaseService struct {
	CasesRepo casesRepository.CasesRepository
}

func NewListCaseService(
	patientRepository *casesRepository.CasesRepository,
) *ListCaseService {
	return &ListCaseService{
		CasesRepo: *patientRepository,
	}
}
