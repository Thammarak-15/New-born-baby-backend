package mom

import (
	createService "new-born-baby-backend/core/mom/command/create"
	deleteService "new-born-baby-backend/core/mom/command/delete_by_uid"
	updateService "new-born-baby-backend/core/mom/command/update_by_uid"
	getByUidService "new-born-baby-backend/core/mom/query/get_by_uid"
	listService "new-born-baby-backend/core/mom/query/list"
)

type MomService struct {
	CreateService      *createService.CreateService
	GetByUidService    *getByUidService.GetByUidService
	UpdateByUidService *updateService.UpdateByUidService
	DeleteByUidService *deleteService.DeleteByUidService
	ListService        *listService.ListService
}

func NewMomService(
	createService *createService.CreateService,
	getByUidService *getByUidService.GetByUidService,
	updateByUidService *updateService.UpdateByUidService,
	deleteByUidService *deleteService.DeleteByUidService,
	listService *listService.ListService,
) *MomService {
	return &MomService{
		CreateService:      createService,
		GetByUidService:    getByUidService,
		UpdateByUidService: updateByUidService,
		DeleteByUidService: deleteByUidService,
		ListService:        listService,
	}

}
