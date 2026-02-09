package children

import (
	createService "new-born-baby-backend/core/children/command/create"
	deleteByUidService "new-born-baby-backend/core/children/command/delete_by_uid"
	updateByUidService "new-born-baby-backend/core/children/command/update_by_uid"
	getByUidService "new-born-baby-backend/core/children/query/get_by_uid"
	listService "new-born-baby-backend/core/children/query/list"
)

type ChildrenService struct {
	CreateService      *createService.CreateService
	UpdateByUidService *updateByUidService.UpdateByUidService
	DeleteByUidService *deleteByUidService.DeleteByUidService
	GetByUidService    *getByUidService.GetByUidService
	ListService        *listService.ListService
}

func NewChildrenService(
	createService *createService.CreateService,
	updateByUidService *updateByUidService.UpdateByUidService,
	deleteByUidService *deleteByUidService.DeleteByUidService,
	getByUidService *getByUidService.GetByUidService,
	listService *listService.ListService,

) *ChildrenService {
	return &ChildrenService{
		CreateService:      createService,
		UpdateByUidService: updateByUidService,
		DeleteByUidService: deleteByUidService,
		GetByUidService:    getByUidService,
		ListService:        listService,
	}

}
