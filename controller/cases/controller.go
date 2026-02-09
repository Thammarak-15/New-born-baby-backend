package cases

import (
	casesService "new-born-baby-backend/core/cases"
	imageProxyService "new-born-baby-backend/core/image_proxy"
)

type CasesController struct {
	CasesService      *casesService.CasesService
	ImageProxyService *imageProxyService.ImageProxyService
}

func NewCasesController(
	casesService *casesService.CasesService,
	imageProxyService *imageProxyService.ImageProxyService,
) *CasesController {
	return &CasesController{
		CasesService:      casesService,
		ImageProxyService: imageProxyService,
	}
}
