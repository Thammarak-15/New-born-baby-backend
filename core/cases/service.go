package cases

import (
	createService "new-born-baby-backend/core/cases/command/create"
	deleteByUidService "new-born-baby-backend/core/cases/command/delete_by_uid"
	updateByUidService "new-born-baby-backend/core/cases/command/update_by_uid"
	updateBulkService "new-born-baby-backend/core/cases/command/update_by_uids"
	getByUidService "new-born-baby-backend/core/cases/query/get_by_uid"
	list "new-born-baby-backend/core/cases/query/list"
)

type CasesService struct {
	CreateService      *createService.CreateCaseService
	GetByUidService    *getByUidService.GetByUidService
	ListService        *list.ListCaseService
	UpdateByUidService *updateByUidService.UpdateCaseService
	DeleteByUidService *deleteByUidService.DeleteCaseService
	UpdateBulkService  *updateBulkService.UpdateBulkService
}

func NewCaseService(
	createService *createService.CreateCaseService,
	getByUidService *getByUidService.GetByUidService,
	listService *list.ListCaseService,
	updateByUidService *updateByUidService.UpdateCaseService,
	deleteByUidService *deleteByUidService.DeleteCaseService,
	updateBulkService *updateBulkService.UpdateBulkService,
) *CasesService {
	return &CasesService{
		CreateService:      createService,
		GetByUidService:    getByUidService,
		ListService:        listService,
		UpdateByUidService: updateByUidService,
		DeleteByUidService: deleteByUidService,
		UpdateBulkService:  updateBulkService,
	}
}
