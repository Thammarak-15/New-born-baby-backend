package update

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
)

type UpdateCaseService struct {
	CasesRepo casesRepository.CasesRepository
}

func NewUpdateCaseService(casesRepository *casesRepository.CasesRepository) *UpdateCaseService {
	return &UpdateCaseService{
		CasesRepo: *casesRepository,
	}
}
