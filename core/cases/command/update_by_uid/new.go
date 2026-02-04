package update

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type UpdateCaseService struct {
	CasesRepo *casesRepository.CasesRepository
	MomRepo   *momRepository.MomRepository
}

func NewUpdateCaseService(
	casesRepository *casesRepository.CasesRepository,
	momRepository *momRepository.MomRepository,
) *UpdateCaseService {
	return &UpdateCaseService{
		CasesRepo: casesRepository,
		MomRepo:   momRepository,
	}
}
