package delete_by_uid

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
)

type DeleteCaseService struct {
	CasesRepository *casesRepository.CasesRepository
}

func NewDeleteCaseService(
	casesRepository *casesRepository.CasesRepository,
) *DeleteCaseService {
	return &DeleteCaseService{
		CasesRepository: casesRepository,
	}
}
