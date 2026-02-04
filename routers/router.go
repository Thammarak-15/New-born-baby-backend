package routers

import (
	db "new-born-baby-backend/config/db"
	ctx "new-born-baby-backend/framework/fiber"

	//controller
	controllerFactory "new-born-baby-backend/controller"
	authController "new-born-baby-backend/controller/auth"
	casesController "new-born-baby-backend/controller/cases"
	imageProxyController "new-born-baby-backend/controller/image_proxy"
	memberController "new-born-baby-backend/controller/member"
	patientController "new-born-baby-backend/controller/patient"
	roleController "new-born-baby-backend/controller/role"

	//core service
	// ImageProxy Sv
	imageProxyCore "new-born-baby-backend/core/image_proxy"
	imageProxySaveFileService "new-born-baby-backend/core/image_proxy/command/save_file"
	imageProxyGetByCasesUidService "new-born-baby-backend/core/image_proxy/query/get_by_case_uid"
	imageProxyGetFileService "new-born-baby-backend/core/image_proxy/query/get_file"

	//patient Sv
	patientCore "new-born-baby-backend/core/patient"
	patientCreateService "new-born-baby-backend/core/patient/command/create"
	patientDeleteService "new-born-baby-backend/core/patient/command/delete_by_uid"
	patientUpdateService "new-born-baby-backend/core/patient/command/update_by_uid"
	patientGetByUidService "new-born-baby-backend/core/patient/query/get_by_uid"
	patientListService "new-born-baby-backend/core/patient/query/list"

	//cases Sv
	casesCore "new-born-baby-backend/core/cases"
	createCasesCoreSv "new-born-baby-backend/core/cases/command/create"
	deleteCasesCoreSv "new-born-baby-backend/core/cases/command/delete_by_uid"
	updateCasesCoreSv "new-born-baby-backend/core/cases/command/update_by_uid"
	getByUidCasesCoreSv "new-born-baby-backend/core/cases/query/get_by_uid"
	listCasesCoreSv "new-born-baby-backend/core/cases/query/list"

	// auth sv
	authFactoryService "new-born-baby-backend/core/auth"
	authLoginService "new-born-baby-backend/core/auth/command/login"
	authLogoutService "new-born-baby-backend/core/auth/command/logout"
	authSendOTPService "new-born-baby-backend/core/auth/command/send_otp"
	authVerifyOTPService "new-born-baby-backend/core/auth/command/verify_otp"

	// member sv
	memberFactoryService "new-born-baby-backend/core/member"
	memberCreateService "new-born-baby-backend/core/member/command/create"
	memberDeleteByUidService "new-born-baby-backend/core/member/command/delete_by_uid"
	memberUpdateByUidService "new-born-baby-backend/core/member/command/update_by_uid"
	memberGetByUidService "new-born-baby-backend/core/member/query/get_by_uid"
	memberListService "new-born-baby-backend/core/member/query/list"

	// role sv
	roleFactoryService "new-born-baby-backend/core/role"
	roleCreateService "new-born-baby-backend/core/role/command/create"
	roleDeleteByUidService "new-born-baby-backend/core/role/command/delete_by_uid"
	roleUpdateByUidService "new-born-baby-backend/core/role/command/update_by_uid"
	roleGetByRoleIdService "new-born-baby-backend/core/role/query/get_by_role_id"
	roleGetByUidService "new-born-baby-backend/core/role/query/get_by_uid"
	roleListService "new-born-baby-backend/core/role/query/list"

	//repository
	factoryRepository "new-born-baby-backend/integration/repository"
	casesRepository "new-born-baby-backend/integration/repository/cases"
	filesRepository "new-born-baby-backend/integration/repository/files"
	memberRepository "new-born-baby-backend/integration/repository/member"
	momRepository "new-born-baby-backend/integration/repository/mom"
	roleRepository "new-born-baby-backend/integration/repository/role"
	verifyOTPRepository "new-born-baby-backend/integration/repository/verify_otp"

	//middleware
	middleware "new-born-baby-backend/middleware/jwt"
)

func SetRouter(r *ctx.FiberRouter) {
	db := db.DBConn
	_ = db

	//repositiry ---------------------------------------------------------------------------------------------------
	casesRepository := casesRepository.New(db)
	filesRepository := filesRepository.New(db)
	momRepository := momRepository.New(db)
	memberRepository := memberRepository.New(db)
	roleRepository := roleRepository.New(db)
	verifyOTPRepository := verifyOTPRepository.New(db)
	factoryRepo := factoryRepository.New(
		casesRepository,
		filesRepository,
		momRepository,
		memberRepository,
		roleRepository,
		verifyOTPRepository,
	)

	// core service ---------------------------------------------------------------------------------------------------
	//image_proxy core
	saveFileImageProxySv := imageProxySaveFileService.NewSaveFileService(factoryRepo.FilesRepository)
	getFileImageProxySv := imageProxyGetFileService.NewGetFileService(factoryRepo.FilesRepository)
	getByCasesUidImageProxySv := imageProxyGetByCasesUidService.NewGetByCaseUidService(factoryRepo.CasesRepository, factoryRepo.FilesRepository, factoryRepo.MomRepository)
	imageProxyFactory := imageProxyCore.NewImageProxyService(saveFileImageProxySv, getFileImageProxySv, getByCasesUidImageProxySv)

	// patient core
	createPatientSv := patientCreateService.NewCreateService(factoryRepo.MomRepository)
	deletePatientSv := patientDeleteService.NewDeleteByUidService(factoryRepo.MomRepository)
	updatePatientSv := patientUpdateService.NewUpdateByUidService(factoryRepo.MomRepository)
	getByUidPatientSv := patientGetByUidService.NewGetByUidService(factoryRepo.MomRepository)
	listPatientService := patientListService.NewListService(factoryRepo.MomRepository)
	patientFactory := patientCore.NewPatientService(
		createPatientSv,
		getByUidPatientSv,
		updatePatientSv,
		deletePatientSv,
		listPatientService,
	)

	// cases core
	createCasesSv := createCasesCoreSv.NewCreateCaseService(factoryRepo.CasesRepository, factoryRepo.FilesRepository)
	getByUidCasesSv := getByUidCasesCoreSv.NewGetByUidService(factoryRepo.CasesRepository)
	listCasesService := listCasesCoreSv.NewListCaseService(factoryRepo.CasesRepository)
	updateCasesSv := updateCasesCoreSv.NewUpdateCaseService(factoryRepo.CasesRepository, factoryRepo.MomRepository)
	deleteCasesSv := deleteCasesCoreSv.NewDeleteCaseService(factoryRepo.CasesRepository)
	casesFactory := casesCore.NewCaseService(createCasesSv, getByUidCasesSv, listCasesService, updateCasesSv, deleteCasesSv)

	// auth service
	authLoginSv := authLoginService.NewLoginService(factoryRepo.MemberRepository)
	authLogoutSv := authLogoutService.NewLogoutService(factoryRepo.MemberRepository)
	authVerifyOTPSv := authVerifyOTPService.NewVerifyOTPService(factoryRepo.MemberRepository, factoryRepo.VerifyOTPRepository)
	authSendOTPSv := authSendOTPService.NewSendOTPService(factoryRepo.MomRepository, factoryRepo.VerifyOTPRepository)
	authFactory := authFactoryService.NewAuthService(
		authLoginSv,
		authLogoutSv,
		authVerifyOTPSv,
		authSendOTPSv,
	)

	// member service
	memberCreateSv := memberCreateService.NewCreateService(factoryRepo.MemberRepository, factoryRepo.RoleRepository)
	memberUpdateByUidSv := memberUpdateByUidService.NewUpdateByUidService(factoryRepo.MemberRepository, factoryRepo.RoleRepository)
	memberDeleteByUidSv := memberDeleteByUidService.NewDeleteByUidService(factoryRepo.MemberRepository)
	memberGetByUidSv := memberGetByUidService.NewGetByUidService(factoryRepo.MemberRepository, factoryRepo.RoleRepository)
	memberListSv := memberListService.NewListService(factoryRepo.MemberRepository, factoryRepo.RoleRepository)
	memberFactory := memberFactoryService.NewMemberService(
		memberCreateSv,
		memberUpdateByUidSv,
		memberDeleteByUidSv,
		memberGetByUidSv,
		memberListSv,
	)

	// role service
	roleCreateSv := roleCreateService.NewCreateService(factoryRepo.RoleRepository)
	roleUpdateByUidSv := roleUpdateByUidService.NewUpdateByUidService(factoryRepo.RoleRepository)
	roleDeleteByUidSv := roleDeleteByUidService.NewDeleteByUidService(factoryRepo.RoleRepository)
	roleGetByRoleIdSv := roleGetByRoleIdService.NewGetByRoleIdService(factoryRepo.RoleRepository)
	roleGetByUidSv := roleGetByUidService.NewGetByUidService(factoryRepo.RoleRepository)
	roleListSv := roleListService.NewListService(factoryRepo.RoleRepository)
	roleFactory := roleFactoryService.NewRoleService(
		roleCreateSv,
		roleUpdateByUidSv,
		roleDeleteByUidSv,
		roleGetByRoleIdSv,
		roleGetByUidSv,
		roleListSv,
	)

	// controller ---------------------------------------------------------------------------------------------------
	imageProxyController := imageProxyController.NewImageProxyController(imageProxyFactory)
	authController := authController.NewAuthController(authFactory)
	memberController := memberController.NewMemberController(memberFactory)
	patientController := patientController.NewPatientController(patientFactory)
	casesController := casesController.NewCasesController(casesFactory)
	roleController := roleController.NewRoleController(roleFactory)
	controllerFactory := controllerFactory.NewController(
		imageProxyController,
		patientController,
		casesController,
		authController,
		memberController,
		roleController,
	)

	// router ------------------------------------------------------------------------------------------------
	backend := r.Group("/backend")
	api := backend.Group("/api")
	v1 := api.Group("/v1")

	groupAuthApi := v1.Group("/auth")
	groupAuthApi.Post("/login", ctx.NewFiberHandler(controllerFactory.AuthController.Login))
	groupAuthApi.Post("/logout", ctx.NewFiberHandler(controllerFactory.AuthController.Logout))
	groupAuthApi.Post("/verify-otp", ctx.NewFiberHandler(controllerFactory.AuthController.VerifyOTP))
	groupAuthApi.Post("/send-otp", ctx.NewFiberHandler(controllerFactory.AuthController.SendOTP))

	imageProxy := v1.Group("image-proxy")
	imageProxy.Post("/save-file", ctx.NewFiberHandler(controllerFactory.ImageProxyController.SaveFile))
	imageProxy.Get("/:uid", ctx.NewFiberHandlerRaw(controllerFactory.ImageProxyController.GetFile))

	album := v1.Group("album")
	album.Post("/", ctx.NewFiberHandler(controllerFactory.ImageProxyController.GetByCasesUid))

	groupPatientApi := v1.Group("/patient")
	groupPatientApi.Post("/", ctx.NewFiberHandler(controllerFactory.PatientController.Create))
	groupPatientApi.Get("/detail/:uid", ctx.NewFiberHandler(controllerFactory.PatientController.GetByUid))
	groupPatientApi.Get("/list_patient", ctx.NewFiberHandler(controllerFactory.PatientController.List))
	groupPatientApi.Put("/:uid", ctx.NewFiberHandler(controllerFactory.PatientController.Update))
	groupPatientApi.Delete("/:uid", ctx.NewFiberHandler(controllerFactory.PatientController.DeleteByUid))

	cases := v1.Group("/cases")
	cases.Post("/", ctx.NewFiberHandler(controllerFactory.CasesController.Create))
	cases.Get("/detail/:uid", ctx.NewFiberHandler(controllerFactory.CasesController.GetByUid))
	cases.Get("/list_cases", ctx.NewFiberHandler(controllerFactory.CasesController.List))
	cases.Put("/:uid", ctx.NewFiberHandler(controllerFactory.CasesController.Update))
	cases.Delete("/:uid", ctx.NewFiberHandler(controllerFactory.CasesController.DeleteByUid))

	groupMemberApi := v1.Group("/member", middleware.AuthMember())
	groupMemberApi.Get("/detail/:uid", ctx.NewFiberHandler(controllerFactory.MemberController.GetByUid))
	groupMemberApi.Get("/list_member", ctx.NewFiberHandler(controllerFactory.MemberController.List))
	groupMemberApi.Post("/", ctx.NewFiberHandler(controllerFactory.MemberController.Create))
	groupMemberApi.Put("/:uid", ctx.NewFiberHandler(controllerFactory.MemberController.UpdateByUid))
	groupMemberApi.Delete("/:uid", ctx.NewFiberHandler(controllerFactory.MemberController.DeleteByUid))

	groupRoleApi := v1.Group("/role", middleware.AuthMember())
	groupRoleApi.Get("/detail-role-id/:role_id", ctx.NewFiberHandler(controllerFactory.RoleController.GetByRoleId))
	groupRoleApi.Get("/detail/:uid", ctx.NewFiberHandler(controllerFactory.RoleController.GetByUid))
	groupRoleApi.Get("/list_roles", ctx.NewFiberHandler(controllerFactory.RoleController.List))
	groupRoleApi.Post("/", ctx.NewFiberHandler(controllerFactory.RoleController.Create))
	groupRoleApi.Put("/:uid", ctx.NewFiberHandler(controllerFactory.RoleController.UpdateByUid))
	groupRoleApi.Delete("/:uid", ctx.NewFiberHandler(controllerFactory.RoleController.DeleteByUid))
}
