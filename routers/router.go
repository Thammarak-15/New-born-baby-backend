package routers

import (
	db "new-born-baby-backend/config/db"
	ctx "new-born-baby-backend/framework/fiber"

	//controller
	controllerFactory "new-born-baby-backend/controller"
	authController "new-born-baby-backend/controller/auth"
	imageProxyController "new-born-baby-backend/controller/image_proxy"
	memberController "new-born-baby-backend/controller/member"
	roleController "new-born-baby-backend/controller/role"

	//core service
	// ImageProxy Sv
	imageProxyCore "new-born-baby-backend/core/image_proxy"
	saveFileImageProxyCoreSv "new-born-baby-backend/core/image_proxy/command/save_file"
	getByCasesUidImageProxyCoreSv "new-born-baby-backend/core/image_proxy/query/get_by_case_uid"
	getFileImageProxyCoreSv "new-born-baby-backend/core/image_proxy/query/get_file"

	// auth sv
	authFactoryService "new-born-baby-backend/core/auth"
	authLoginService "new-born-baby-backend/core/auth/command/login"
	authLogoutService "new-born-baby-backend/core/auth/command/logout"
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
	patientRepository "new-born-baby-backend/integration/repository/patient"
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
	patientRepository := patientRepository.New(db)
	memberRepository := memberRepository.New(db)
	roleRepository := roleRepository.New(db)
	verifyOTPRepository := verifyOTPRepository.New(db)
	factoryRepo := factoryRepository.New(
		casesRepository,
		filesRepository,
		patientRepository,
		memberRepository,
		roleRepository,
		verifyOTPRepository,
	)

	// core service ---------------------------------------------------------------------------------------------------
	//image_proxy core
	saveFileImageProxySv := saveFileImageProxyCoreSv.NewSaveFileService(factoryRepo.FilesRepository)
	getFileImageProxySv := getFileImageProxyCoreSv.NewGetFileService(factoryRepo.FilesRepository)
	getByCasesUidImageProxySv := getByCasesUidImageProxyCoreSv.NewGetByCaseUidService(factoryRepo.CasesRepository, factoryRepo.FilesRepository, factoryRepo.PatientRepository)
	imageProxyFactory := imageProxyCore.NewImageProxyService(saveFileImageProxySv, getFileImageProxySv, getByCasesUidImageProxySv)

	// auth service
	authLoginSv := authLoginService.NewLoginService(factoryRepo.MemberRepository)
	authLogoutSv := authLogoutService.NewLogoutService(factoryRepo.MemberRepository)
	authVerifyOTPSv := authVerifyOTPService.NewVerifyOTPService(factoryRepo.MemberRepository, factoryRepo.VerifyOTPRepository)
	authFactory := authFactoryService.NewAuthService(
		authLoginSv,
		authLogoutSv,
		authVerifyOTPSv,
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
	roleController := roleController.NewRoleController(roleFactory)
	controllerFactory := controllerFactory.NewController(
		imageProxyController,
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

	imageProxy := v1.Group("image-proxy")
	imageProxy.Post("/save-file", ctx.NewFiberHandler(controllerFactory.ImageProxyController.SaveFile))
	imageProxy.Get("/:uid", ctx.NewFiberHandlerRaw(controllerFactory.ImageProxyController.GetFile))

	album := v1.Group("album")
	album.Post("/", ctx.NewFiberHandler(controllerFactory.ImageProxyController.GetByCasesUid))

	groupMemberApi := v1.Group("/member", middleware.AuthMember())
	groupMemberApi.Get("/detail/:uid", ctx.NewFiberHandler(controllerFactory.MemberController.GetByUid))
	groupMemberApi.Get("/list", ctx.NewFiberHandler(controllerFactory.MemberController.List))
	groupMemberApi.Post("/", ctx.NewFiberHandler(controllerFactory.MemberController.Create))
	groupMemberApi.Put("/:uid", ctx.NewFiberHandler(controllerFactory.MemberController.UpdateByUid))
	groupMemberApi.Delete("/:uid", ctx.NewFiberHandler(controllerFactory.MemberController.DeleteByUid))

	groupRoleApi := v1.Group("/role", middleware.AuthMember())
	groupRoleApi.Get("/detail-role-id/:role_id", ctx.NewFiberHandler(controllerFactory.RoleController.GetByRoleId))
	groupRoleApi.Get("/detail/:uid", ctx.NewFiberHandler(controllerFactory.RoleController.GetByUid))
	groupRoleApi.Get("/list", ctx.NewFiberHandler(controllerFactory.RoleController.List))
	groupRoleApi.Post("/", ctx.NewFiberHandler(controllerFactory.RoleController.Create))
	groupRoleApi.Put("/:uid", ctx.NewFiberHandler(controllerFactory.RoleController.UpdateByUid))
	groupRoleApi.Delete("/:uid", ctx.NewFiberHandler(controllerFactory.RoleController.DeleteByUid))
}
