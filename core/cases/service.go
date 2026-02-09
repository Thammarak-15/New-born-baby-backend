package cases

import (
	createService "new-born-baby-backend/core/cases/command/create"
	deleteByUidService "new-born-baby-backend/core/cases/command/delete_by_uid"
	updateByUidService "new-born-baby-backend/core/cases/command/update_by_uid"
	updateBulkService "new-born-baby-backend/core/cases/command/update_by_uids"
	getByUidService "new-born-baby-backend/core/cases/query/get_by_uid"
	listService "new-born-baby-backend/core/cases/query/list"
)

type CasesService struct {
	CreateService      *createService.CreateService
	GetByUidService    *getByUidService.GetByUidService
	ListService        *listService.ListCaseService
	UpdateByUidService *updateByUidService.UpdateByUidService
	DeleteByUidService *deleteByUidService.DeleteByUidService
	UpdateBulkService  *updateBulkService.UpdateBulkService
}

func NewCaseService(
	createService *createService.CreateService,
	getByUidService *getByUidService.GetByUidService,
	listService *listService.ListCaseService,
	updateByUidService *updateByUidService.UpdateByUidService,
	deleteByUidService *deleteByUidService.DeleteByUidService,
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
