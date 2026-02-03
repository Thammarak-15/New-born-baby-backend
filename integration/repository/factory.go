package repository

import (
	casesRepo "new-born-baby-backend/integration/repository/cases"
	filesRepo "new-born-baby-backend/integration/repository/files"
	momRepo "new-born-baby-backend/integration/repository/mom"
)

type Repository struct {
	CasesRepository   *casesRepo.CasesRepository
	FilesRepository   *filesRepo.FilesReposiory
	MomRepository     *momRepo.MomRepository
}

func New(casesRepository *casesRepo.CasesRepository,
	filesRepository *filesRepo.FilesReposiory,
	momRepository *momRepo.MomRepository) *Repository {
	return &Repository{
		CasesRepository:   casesRepository,
		FilesRepository:   filesRepository,
		MomRepository:     momRepository,
	}
}
