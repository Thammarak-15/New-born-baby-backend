package get_by_uid

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
)

type GetByUidService struct {
	CasesRepository *casesRepository.CasesRepository
}

func NewGetByUidService(
	casesRepository *casesRepository.CasesRepository,
) *GetByUidService {
	return &GetByUidService{
		CasesRepository: casesRepository,
	}
}
