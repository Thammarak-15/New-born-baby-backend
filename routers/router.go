package routers

import (
	db "new-born-baby-backend/config/db"
	ctx "new-born-baby-backend/framework/fiber"

	// script
	filesScriptController "new-born-baby-backend/controller/script/files"
	momScriptController "new-born-baby-backend/controller/script/mom"

	//controller
	controllerFactory "new-born-baby-backend/controller"
	authController "new-born-baby-backend/controller/auth"
	casesController "new-born-baby-backend/controller/cases"
	childrenController "new-born-baby-backend/controller/children"
	imageProxyController "new-born-baby-backend/controller/image_proxy"
	memberController "new-born-baby-backend/controller/member"
	momController "new-born-baby-backend/controller/mom"
	roleController "new-born-baby-backend/controller/role"

	//core service
	// ImageProxy Sv
	imageProxyCore "new-born-baby-backend/core/image_proxy"
	imageProxyDeleteFileService "new-born-baby-backend/core/image_proxy/command/delete_file"
	imageProxySaveFileService "new-born-baby-backend/core/image_proxy/command/save_file"
	imageProxyGetByCasesUidService "new-born-baby-backend/core/image_proxy/query/get_by_case_uid"
	imageProxyGetFileService "new-born-baby-backend/core/image_proxy/query/get_file"

	//mom Sv
	momFactoryService "new-born-baby-backend/core/mom"
	momCreateService "new-born-baby-backend/core/mom/command/create"
	momDeleteService "new-born-baby-backend/core/mom/command/delete_by_uid"
	momUpdateService "new-born-baby-backend/core/mom/command/update_by_uid"
	momGetByUidService "new-born-baby-backend/core/mom/query/get_by_uid"
	momListService "new-born-baby-backend/core/mom/query/list"

	//children Sv
	childrenFactoryService "new-born-baby-backend/core/children"
	childrenCreateService "new-born-baby-backend/core/children/command/create"
	childrenDeleteByUidService "new-born-baby-backend/core/children/command/delete_by_uid"
	childrenUpdateByUidService "new-born-baby-backend/core/children/command/update_by_uid"
	childrenGetByUidService "new-born-baby-backend/core/children/query/get_by_uid"
	childrenListService "new-born-baby-backend/core/children/query/list"

	//cases Sv
	casesFactoryService "new-born-baby-backend/core/cases"
	casesCreateService "new-born-baby-backend/core/cases/command/create"
	casesDeleteService "new-born-baby-backend/core/cases/command/delete_by_uid"
	casesUpdateByUidService "new-born-baby-backend/core/cases/command/update_by_uid"
	casesUpdateBulkService "new-born-baby-backend/core/cases/command/update_by_uids"
	casesGetByUidService "new-born-baby-backend/core/cases/query/get_by_uid"
	casesListService "new-born-baby-backend/core/cases/query/list"

	// auth sv
	authFactoryService "new-born-baby-backend/core/auth"
	authLoginService "new-born-baby-backend/core/auth/command/login"
	authLogoutService "new-born-baby-backend/core/auth/command/logout"
	authRefreshTokenService "new-born-baby-backend/core/auth/command/refresh_token"
	authSendOTPService "new-born-baby-backend/core/auth/command/send_otp"
	authVerifyOTPService "new-born-baby-backend/core/auth/command/verify_otp"
	authGetCurrentUserService "new-born-baby-backend/core/auth/query/get_current_user"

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
	childrenRepository "new-born-baby-backend/integration/repository/children"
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
	childrenRepository := childrenRepository.New(db)
	factoryRepo := factoryRepository.New(
		casesRepository,
		filesRepository,
		momRepository,
		memberRepository,
		roleRepository,
		verifyOTPRepository,
		childrenRepository,
	)

	// core service ---------------------------------------------------------------------------------------------------
	//image_proxy core
	saveFileImageProxySv := imageProxySaveFileService.NewSaveFileService(factoryRepo.FilesRepository, factoryRepo.MemberRepository)
	getFileImageProxySv := imageProxyGetFileService.NewGetFileService(factoryRepo.FilesRepository)
	getByCasesUidImageProxySv := imageProxyGetByCasesUidService.NewGetByCaseUidService(factoryRepo.CasesRepository, factoryRepo.ChildrenRepository, factoryRepo.FilesRepository, factoryRepo.MomRepository, factoryRepo.MemberRepository)
	deleteFileImageProxySv := imageProxyDeleteFileService.NewDeleteFileService(factoryRepo.FilesRepository, factoryRepo.MemberRepository)
	imageProxyFactory := imageProxyCore.NewImageProxyService(saveFileImageProxySv, getFileImageProxySv, getByCasesUidImageProxySv, deleteFileImageProxySv)

	// mom core
	momCreateSv := momCreateService.NewCreateService(factoryRepo.MomRepository)
	momDeleteSv := momDeleteService.NewDeleteByUidService(factoryRepo.MomRepository)
	momUpdateSv := momUpdateService.NewUpdateByUidService(factoryRepo.MomRepository)
	momGetByUidSv := momGetByUidService.NewGetByUidService(factoryRepo.MomRepository)
	momListSv := momListService.NewListService(factoryRepo.MomRepository)
	momFactory := momFactoryService.NewMomService(
		momCreateSv,
		momGetByUidSv,
		momUpdateSv,
		momDeleteSv,
		momListSv,
	)

	//children core
	childrenCreateSv := childrenCreateService.NewCreateService(factoryRepo.ChildrenRepository, factoryRepo.MomRepository, factoryRepo.CasesRepository)
	childrenUpdateByUidSv := childrenUpdateByUidService.NewUpdateByUidService(factoryRepo.ChildrenRepository)
	childrenDeleteByUidSv := childrenDeleteByUidService.NewDeleteByUidService(factoryRepo.ChildrenRepository)
	childrenGetByUidSv := childrenGetByUidService.NewGetByUidService(factoryRepo.ChildrenRepository)
	childrenListSv := childrenListService.NewListService(factoryRepo.ChildrenRepository)
	childrenFactory := childrenFactoryService.NewChildrenService(
		childrenCreateSv,
		childrenUpdateByUidSv,
		childrenDeleteByUidSv,
		childrenGetByUidSv,
		childrenListSv,
	)

	// cases core
	casesCreateSv := casesCreateService.NewCreateService(factoryRepo.CasesRepository, factoryRepo.FilesRepository, factoryRepo.ChildrenRepository)
	casesGetByUidSv := casesGetByUidService.NewGetByUidService(factoryRepo.CasesRepository, factoryRepo.ChildrenRepository, factoryRepo.FilesRepository, factoryRepo.MomRepository, factoryRepo.MemberRepository)
	casesListSv := casesListService.NewListCaseService(factoryRepo.CasesRepository)
	casesUpdateByUidSv := casesUpdateByUidService.NewUpdateByUidService(factoryRepo.CasesRepository, factoryRepo.ChildrenRepository, factoryRepo.MomRepository)
	casesDeleteSv := casesDeleteService.NewDeleteByUidService(factoryRepo.CasesRepository, factoryRepo.ChildrenRepository, factoryRepo.FilesRepository, factoryRepo.MemberRepository)
	casesUpdateBulkSv := casesUpdateBulkService.NewUpdateBulkService(factoryRepo.CasesRepository, factoryRepo.ChildrenRepository, factoryRepo.MomRepository)
	casesFactory := casesFactoryService.NewCaseService(
		casesCreateSv,
		casesGetByUidSv,
		casesListSv,
		casesUpdateByUidSv,
		casesDeleteSv,
		casesUpdateBulkSv,
	)

	// auth service
	authLoginSv := authLoginService.NewLoginService(factoryRepo.MemberRepository)
	authLogoutSv := authLogoutService.NewLogoutService(factoryRepo.MemberRepository)
	authVerifyOTPSv := authVerifyOTPService.NewVerifyOTPService(factoryRepo.MemberRepository, factoryRepo.VerifyOTPRepository)
	authSendOTPSv := authSendOTPService.NewSendOTPService(factoryRepo.CasesRepository, factoryRepo.MomRepository, factoryRepo.VerifyOTPRepository)
	authGetCurrentUserSv := authGetCurrentUserService.NewGetCurrentUserService(factoryRepo.MemberRepository)
	authRefreshTokenSv := authRefreshTokenService.NewRefreshTokenService(factoryRepo.MemberRepository)
	authFactory := authFactoryService.NewAuthService(
		authLoginSv,
		authLogoutSv,
		authVerifyOTPSv,
		authSendOTPSv,
		authGetCurrentUserSv,
		authRefreshTokenSv,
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
	momController := momController.NewMomController(momFactory)
	casesController := casesController.NewCasesController(casesFactory, imageProxyFactory)
	roleController := roleController.NewRoleController(roleFactory)
	childrenController := childrenController.NewChildrenController(childrenFactory)
	controllerFactory := controllerFactory.NewController(
		imageProxyController,
		momController,
		casesController,
		authController,
		memberController,
		roleController,
		childrenController,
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
	groupAuthApi.Post("/refresh-token", middleware.AuthRefreshToken(), ctx.NewFiberHandler(controllerFactory.AuthController.RefreshToken))

	groupUserApi := v1.Group("/user", middleware.AuthMember())
	groupUserApi.Get("/me", ctx.NewFiberHandler(controllerFactory.AuthController.GetCurrentUser))

	imageProxy := v1.Group("image-proxy")
	imageProxy.Post("/save-file", ctx.NewFiberHandler(controllerFactory.ImageProxyController.SaveFile))
	imageProxy.Get("/:uid", ctx.NewFiberHandlerRaw(controllerFactory.ImageProxyController.GetFile))
	imageProxy.Delete("/:uid", ctx.NewFiberHandler(controllerFactory.ImageProxyController.DeleteFile))

	album := v1.Group("album")
	album.Post("/", ctx.NewFiberHandler(controllerFactory.ImageProxyController.GetByCasesUid))

	groupMomApi := v1.Group("/mom", middleware.AuthMember())
	groupMomApi.Post("/", ctx.NewFiberHandler(controllerFactory.MomController.Create))
	groupMomApi.Get("/detail/:uid", ctx.NewFiberHandler(controllerFactory.MomController.GetByUid))
	groupMomApi.Get("/list", ctx.NewFiberHandler(controllerFactory.MomController.List))
	groupMomApi.Put("/:uid", ctx.NewFiberHandler(controllerFactory.MomController.Update))
	groupMomApi.Delete("/:uid", ctx.NewFiberHandler(controllerFactory.MomController.DeleteByUid))

	groupChildrenApi := v1.Group("/children", middleware.AuthMember())
	groupChildrenApi.Post("/", ctx.NewFiberHandler(controllerFactory.ChildrenController.Create))
	groupChildrenApi.Get("/detail/:uid", ctx.NewFiberHandler(controllerFactory.ChildrenController.GetByUid))
	groupChildrenApi.Get("/list", ctx.NewFiberHandler(controllerFactory.ChildrenController.List))
	groupChildrenApi.Put("/:uid", ctx.NewFiberHandler(controllerFactory.ChildrenController.Update))
	groupChildrenApi.Delete("/:uid", ctx.NewFiberHandler(controllerFactory.ChildrenController.DeleteByUid))

	groupCasesApi := v1.Group("/cases")
	groupCasesApi.Post("/", middleware.AuthMember(), ctx.NewFiberHandler(controllerFactory.CasesController.Create))
	groupCasesApi.Get("/detail/:uid", ctx.NewFiberHandler(controllerFactory.CasesController.GetByUid))
	groupCasesApi.Get("/list", ctx.NewFiberHandler(controllerFactory.CasesController.List))
	groupCasesApi.Put("/multiple", middleware.AuthMember(), ctx.NewFiberHandler(controllerFactory.CasesController.UpdateBulk))
	groupCasesApi.Put("/:uid", middleware.AuthMember(), ctx.NewFiberHandler(controllerFactory.CasesController.Update))
	groupCasesApi.Delete("/:uid", middleware.AuthMember(), ctx.NewFiberHandler(controllerFactory.CasesController.DeleteByUid))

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

	groupScriptApi := v1.Group("/script")
	groupScriptApi.Get("/load-mom", ctx.NewFiberHandler(momScriptController.LoadMom))
	groupScriptApi.Get("/delete-file-temp", ctx.NewFiberHandler(filesScriptController.DeleteFileTemp))
}
