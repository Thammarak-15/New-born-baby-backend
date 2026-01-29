package patient

import (
	createService "new-born-baby-backend/core/patient/command/create"
	deleteService "new-born-baby-backend/core/patient/command/delete_by_uid"
	updateService "new-born-baby-backend/core/patient/command/update_by_uid"
	getByUidService "new-born-baby-backend/core/patient/query/get_by_uid"
	listService "new-born-baby-backend/core/patient/query/list"
)

type PatientService struct {
	CreateService      *createService.CreatePatientService
	GetByUidService    *getByUidService.GetByUidService
	UpdateByUidService *updateService.UpdateByUidService
	DeleteByUidService *deleteService.DeleteByUidService
	ListService        *listService.ListPatientService
}

func NewPatientService(
	createService *createService.CreatePatientService,
	getByUidService *getByUidService.GetByUidService,
	updateByUidService *updateService.UpdateByUidService,
	deleteByUidService *deleteService.DeleteByUidService,
	listService *listService.ListPatientService,
) *PatientService {
	return &PatientService{
		CreateService:      createService,
		GetByUidService:    getByUidService,
		UpdateByUidService: updateByUidService,
		DeleteByUidService: deleteByUidService,
		ListService:        listService,
	}

}
