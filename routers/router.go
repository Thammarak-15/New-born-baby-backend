package routers

import (
	db "new-born-baby-backend/config/db"
	ctx "new-born-baby-backend/framework/fiber"

	//controller
	controllerFactory "new-born-baby-backend/controller"
	casesController "new-born-baby-backend/controller/cases"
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

	//cases Sv
	casesCore "new-born-baby-backend/core/cases"
	createCasesCoreSv "new-born-baby-backend/core/cases/command/create"
	deleteCasesCoreSv "new-born-baby-backend/core/cases/command/delete_by_uid"
	updateCasesCoreSv "new-born-baby-backend/core/cases/command/update_by_uid"
	getByUidCasesCoreSv "new-born-baby-backend/core/cases/query/get_by_uid"
	listCasesCoreSv "new-born-baby-backend/core/cases/query/list"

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

	// cases core
	createCasesSv := createCasesCoreSv.NewCreateCaseService(factoryRepo.CasesRepository, factoryRepo.FilesRepository)
	getByUidCasesSv := getByUidCasesCoreSv.NewGetByUidService(factoryRepo.CasesRepository)
	listCasesService := listCasesCoreSv.NewListCaseService(factoryRepo.CasesRepository)
	updateCasesSv := updateCasesCoreSv.NewUpdateCaseService(factoryRepo.CasesRepository)
	deleteCasesSv := deleteCasesCoreSv.NewDeleteCaseService(factoryRepo.CasesRepository)
	casesFactory := casesCore.NewCaseService(createCasesSv, getByUidCasesSv, listCasesService, updateCasesSv, deleteCasesSv)

	// controller ---------------------------------------------------------------------------------------------------
	imageProxyController := imageProxyController.NewImageProxyController(imageProxyFactory)
	patientController := patientController.NewPatientController(patientFactory)
	casesController := casesController.NewCasesController(casesFactory)
	controllerFactory := controllerFactory.NewController(imageProxyController, patientController, casesController)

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

	cases := v1.Group("/cases")
	cases.Post("/", ctx.NewFiberHandler(controllerFactory.CasesController.Create))
	cases.Get("/detail/:uid", ctx.NewFiberHandler(controllerFactory.CasesController.GetByUid))
	cases.Get("/list", ctx.NewFiberHandler(controllerFactory.CasesController.List))
	cases.Put("/:uid", ctx.NewFiberHandler(controllerFactory.CasesController.Update))
	cases.Delete("/:uid", ctx.NewFiberHandler(controllerFactory.CasesController.DeleteByUid))

}
