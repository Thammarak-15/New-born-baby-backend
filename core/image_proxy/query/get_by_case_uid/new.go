package getbycaseuid

import (
	casesRepository "new-born-baby-backend/integration/repository/cases"
	filesRepository "new-born-baby-backend/integration/repository/files"
	momRepository "new-born-baby-backend/integration/repository/mom"
)

type GetByCaseUidService struct {
	FilesRepository *filesRepository.FilesReposiory
	CasesRepository *casesRepository.CasesRepository
	MomRepository   *momRepository.MomRepository
}

func NewGetByCaseUidService(
	casesRepository *casesRepository.CasesRepository,
	filesRepository *filesRepository.FilesReposiory,
	momRepository *momRepository.MomRepository,

) *GetByCaseUidService {
	return &GetByCaseUidService{
		FilesRepository: filesRepository,
		CasesRepository: casesRepository,
		MomRepository:   momRepository,
	}
}
