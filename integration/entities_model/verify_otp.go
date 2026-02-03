package entitiesmodel

import (
	"time"

	uuid "github.com/satori/go.uuid"
)

type VerifyOTP struct {
	Model
	MemberUid *uuid.UUID `json:"member_uid"`
	TypeOTP   string     `json:"type_otp"`
	OTPHash   string     `json:"otp_hash"`
	RefCode   string     `json:"ref_code"`
	ExpiredAt time.Time  `json:"expired_at"`
	UsedAt    *time.Time `json:"used_at"`
}
