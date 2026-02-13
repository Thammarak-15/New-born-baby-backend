package refresh_token

import (
	"new-born-baby-backend/integration/repository/member"
)

type RefreshTokenService struct {
	MemberRepository *member.MemberRepository
}

func NewRefreshTokenService(
	memberRepo *member.MemberRepository,
) *RefreshTokenService {
	return &RefreshTokenService{
		MemberRepository: memberRepo,
	}
}
