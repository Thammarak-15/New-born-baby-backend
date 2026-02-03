package core

import (
	authService "new-born-baby-backend/core/auth"
	imageProxyService "new-born-baby-backend/core/image_proxy"
	memberService "new-born-baby-backend/core/member"
	roleService "new-born-baby-backend/core/role"
)

type Factory struct {
	ImageProxyServices *imageProxyService.ImageProxyService
	AuthService        *authService.AuthService
	MemberService      *memberService.MemberService
	RoleService        *roleService.RoleService
}

func NewFactory(
	imageProxyServices *imageProxyService.ImageProxyService,
	authService *authService.AuthService,
	memberService *memberService.MemberService,
	roleService *roleService.RoleService,
) *Factory {
	return &Factory{
		ImageProxyServices: imageProxyServices,
		AuthService:        authService,
		MemberService:      memberService,
		RoleService:        roleService,
	}
}
