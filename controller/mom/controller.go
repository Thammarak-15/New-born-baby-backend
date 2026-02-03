package mom

import (
	momService "new-born-baby-backend/core/mom"
)

type MomController struct {
	MomService *momService.MomService
}

func NewMomController(
	momService *momService.MomService,
) *MomController {
	return &MomController{
		MomService: momService,
	}
}
