package member

import (
	memberService "new-born-baby-backend/core/member"
)

type MemberController struct {
	MemberService *memberService.MemberService
}

func NewMemberController(
	memberService *memberService.MemberService,
) *MemberController {
	return &MemberController{
		MemberService: memberService,
	}
}
