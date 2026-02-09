package core

import (
	authService "new-born-baby-backend/core/auth"
	casesService "new-born-baby-backend/core/cases"
	childrenService "new-born-baby-backend/core/children"
	imageProxyService "new-born-baby-backend/core/image_proxy"
	memberService "new-born-baby-backend/core/member"
	momService "new-born-baby-backend/core/mom"
	roleService "new-born-baby-backend/core/role"
)

type Factory struct {
	ImageProxyServices *imageProxyService.ImageProxyService
	AuthService        *authService.AuthService
	MemberService      *memberService.MemberService
	RoleService        *roleService.RoleService
	CasesService       *casesService.CasesService
	ChildrenService    *childrenService.ChildrenService
	MomService         *momService.MomService
}

func NewFactory(
	imageProxyServices *imageProxyService.ImageProxyService,
	authService *authService.AuthService,
	memberService *memberService.MemberService,
	roleService *roleService.RoleService,
	casesService *casesService.CasesService,
	childrenService *childrenService.ChildrenService,
	momService *momService.MomService,
) *Factory {
	return &Factory{
		ImageProxyServices: imageProxyServices,
		AuthService:        authService,
		MemberService:      memberService,
		RoleService:        roleService,
		CasesService:       casesService,
		ChildrenService:    childrenService,
		MomService:         momService,
	}
}
