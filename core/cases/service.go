package cases

import (
	createService "new-born-baby-backend/core/cases/command/create"
	delete_by_uid "new-born-baby-backend/core/cases/command/delete_by_uid"
	update_by_uid "new-born-baby-backend/core/cases/command/update_by_uid"
	GetByUidService "new-born-baby-backend/core/cases/query/get_by_uid"
	list "new-born-baby-backend/core/cases/query/list"
)

type CasesService struct {
	CreateService      *createService.CreateCaseService
	GetByUidService    *GetByUidService.GetByUidService
	ListService        *list.ListCaseService
	UpdateByUidService *update_by_uid.UpdateCaseService
	DeleteByUidService *delete_by_uid.DeleteCaseService
}

func NewCaseService(
	createService *createService.CreateCaseService,
	getByUidService *GetByUidService.GetByUidService,
	listService *list.ListCaseService,
	updateByUidService *update_by_uid.UpdateCaseService,
	deleteByUidService *delete_by_uid.DeleteCaseService,
) *CasesService {
	return &CasesService{
		CreateService:      createService,
		GetByUidService:    getByUidService,
		ListService:        listService,
		UpdateByUidService: updateByUidService,
		DeleteByUidService: deleteByUidService,
	}
}
