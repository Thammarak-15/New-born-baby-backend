package children

import (
	children "new-born-baby-backend/core/children"
)

type ChildrenController struct {
	ChildrenService *children.ChildrenService
}

func NewChildrenController(
	childrenService *children.ChildrenService,
) *ChildrenController {
	return &ChildrenController{
		ChildrenService: childrenService,
	}
}
