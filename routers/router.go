package routers

import (
	db "new-born-baby-backend/config/db"
	ctx "new-born-baby-backend/framework/fiber"

	//controller
	controllerFactory "new-born-baby-backend/controller"
	imageProxyController "new-born-baby-backend/controller/image_proxy"
	patientController "new-born-baby-backend/controller/patient"

	//core service
	// ImageProxy Sv
	imageProxyCore "new-born-baby-backend/core/image_proxy"
	saveFileImageProxyCoreSv "new-born-baby-backend/core/image_proxy/command/save_file"
	getByCasesUidImageProxyCoreSv "new-born-baby-backend/core/image_proxy/query/get_by_case_uid"
	getFileImageProxyCoreSv "new-born-baby-backend/core/image_proxy/query/get_file"

	//patient Sv
	patientCore "new-born-baby-backend/core/patient"
	createPatientCoreSv "new-born-baby-backend/core/patient/command/create"
	deletePatientCoreSv "new-born-baby-backend/core/patient/command/delete_by_uid"
	updatePatientCoreSv "new-born-baby-backend/core/patient/command/update_by_uid"
	getByUidPatientCoreSv "new-born-baby-backend/core/patient/query/get_by_uid"
	ListPatientCoreSv "new-born-baby-backend/core/patient/query/list"

	//repository
	factoryRepository "new-born-baby-backend/integration/repository"
	casesRepository "new-born-baby-backend/integration/repository/cases"
	filesRepository "new-born-baby-backend/integration/repository/files"
	patientRepository "new-born-baby-backend/integration/repository/patient"
)

func SetRouter(r *ctx.FiberRouter) {
	db := db.DBConn
	_ = db

	//repositiry ---------------------------------------------------------------------------------------------------
	casesRepository := casesRepository.New(db)
	filesRepository := filesRepository.New(db)
	patientRepository := patientRepository.New(db)
	factoryRepo := factoryRepository.New(
		casesRepository,
		filesRepository,
		patientRepository,
	)

	// core service ---------------------------------------------------------------------------------------------------
	//image_proxy core
	saveFileImageProxySv := saveFileImageProxyCoreSv.NewSaveFileService(factoryRepo.FilesRepository)
	getFileImageProxySv := getFileImageProxyCoreSv.NewGetFileService(factoryRepo.FilesRepository)
	getByCasesUidImageProxySv := getByCasesUidImageProxyCoreSv.NewGetByCaseUidService(factoryRepo.CasesRepository, factoryRepo.FilesRepository, factoryRepo.PatientRepository)
	imageProxyFactory := imageProxyCore.NewImageProxyService(saveFileImageProxySv, getFileImageProxySv, getByCasesUidImageProxySv)

	// patient core
	createPatientSv := createPatientCoreSv.NewCreatePatientService(factoryRepo.PatientRepository)
	deletePatientSv := deletePatientCoreSv.NewDeleteByUidService(factoryRepo.PatientRepository)
	updatePatientSv := updatePatientCoreSv.NewUpdateByUidService(factoryRepo.PatientRepository)
	getByUidPatientSv := getByUidPatientCoreSv.NewGetByUidService(factoryRepo.PatientRepository)
	listPatientService := ListPatientCoreSv.NewListPatientService(factoryRepo.PatientRepository)

	patientFactory := patientCore.NewPatientService(createPatientSv, getByUidPatientSv, updatePatientSv, deletePatientSv, listPatientService)

	// controller ---------------------------------------------------------------------------------------------------
	imageProxyController := imageProxyController.NewImageProxyController(imageProxyFactory)
	patientController := patientController.NewPatientController(patientFactory)
	controllerFactory := controllerFactory.NewController(
		imageProxyController,
		patientController,
	)

	// router ------------------------------------------------------------------------------------------------
	backend := r.Group("/backend")
	api := backend.Group("/api")
	v1 := api.Group("/v1")

	imageProxy := v1.Group("image-proxy")
	imageProxy.Post("/save-file", ctx.NewFiberHandler(controllerFactory.ImageProxyController.SaveFile))
	imageProxy.Get("/:uid", ctx.NewFiberHandlerRaw(controllerFactory.ImageProxyController.GetFile))

	album := v1.Group("album")
	album.Post("/", ctx.NewFiberHandler(controllerFactory.ImageProxyController.GetByCasesUid))

	patient := v1.Group("/patient")
	patient.Post("/", ctx.NewFiberHandler(controllerFactory.PatientController.Create))
	patient.Get("/detail/:uid", ctx.NewFiberHandler(controllerFactory.PatientController.GetByUid))
	patient.Get("/list", ctx.NewFiberHandler(controllerFactory.PatientController.List))
	patient.Put("/:uid", ctx.NewFiberHandler(controllerFactory.PatientController.Update))
	patient.Delete("/:uid", ctx.NewFiberHandler(controllerFactory.PatientController.DeleteByUid))

}
