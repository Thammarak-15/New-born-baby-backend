package list

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
)

type ListCaseService struct {
	CasesRepository *casesRepository.CasesRepository
}

func NewListCaseService(
	casesRepository *casesRepository.CasesRepository,
) *ListCaseService {
	return &ListCaseService{
		CasesRepository: casesRepository,
	}
}
