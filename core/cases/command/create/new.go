package create

import (
	cases "new-born-baby-backend/integration/repository/cases"
	files "new-born-baby-backend/integration/repository/files"
)

type CreateCaseService struct {
	CasesRepo *cases.CasesRepository
	FilesRepo *files.FilesReposiory
}

func NewCreateCaseService(casesRepo *cases.CasesRepository, filesRepo *files.FilesReposiory) *CreateCaseService {
	return &CreateCaseService{
		CasesRepo: casesRepo,
		FilesRepo: filesRepo,
	}
}
