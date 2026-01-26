package routers

import (
	db "new-born-baby-backend/config/db"
	ctx "new-born-baby-backend/framework/fiber"

	//controller
	controllerFactory "new-born-baby-backend/controller"
	imageProxyController "new-born-baby-backend/controller/image_proxy"

	//core service
	// ImageProxy Sv
	imageProxyCore "new-born-baby-backend/core/image_proxy"
	saveFileImageProxyCoreSv "new-born-baby-backend/core/image_proxy/command/save_file"
	getByCasesUidImageProxyCoreSv "new-born-baby-backend/core/image_proxy/query/get_by_case_uid"
	getFileImageProxyCoreSv "new-born-baby-backend/core/image_proxy/query/get_file"

	//repository
	factoryRepository "new-born-baby-backend/integration/repository"
	casesRepository "new-born-baby-backend/integration/repository/cases"
	patientRepository "new-born-baby-backend/integration/repository/patient"

	filesRepository "new-born-baby-backend/integration/repository/files"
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

	// controller ---------------------------------------------------------------------------------------------------
	imageProxyController := imageProxyController.NewImageProxyController(imageProxyFactory)
	controllerFactory := controllerFactory.NewController(
		imageProxyController,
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

}
