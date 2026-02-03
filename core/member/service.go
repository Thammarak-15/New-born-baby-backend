package member

import (
	createService "new-born-baby-backend/core/member/command/create"
	deleteByUidService "new-born-baby-backend/core/member/command/delete_by_uid"
	updateByUidService "new-born-baby-backend/core/member/command/update_by_uid"
	getByUidService "new-born-baby-backend/core/member/query/get_by_uid"
	listService "new-born-baby-backend/core/member/query/list"
)

type MemberService struct {
	CreateService      *createService.CreateService
	UpdateByUidService *updateByUidService.UpdateByUidService
	DeleteByUidService *deleteByUidService.DeleteByUidService
	GetByUidService    *getByUidService.GetByUidService
	ListService        *listService.ListService
}

func NewMemberService(
	createService *createService.CreateService,
	updateByUidService *updateByUidService.UpdateByUidService,
	deleteByUidService *deleteByUidService.DeleteByUidService,
	getByUidService *getByUidService.GetByUidService,
	listService *listService.ListService,
) *MemberService {
	return &MemberService{
		CreateService:      createService,
		UpdateByUidService: updateByUidService,
		DeleteByUidService: deleteByUidService,
		GetByUidService:    getByUidService,
		ListService:        listService,
	}
}
