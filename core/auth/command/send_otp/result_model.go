package send_otp

import (
	"time"
)

type ResultModel struct {
	MomUid    string    `json:"mom_uid"`
	TypeOTP   string    `json:"type_otp"`
	RefCode   string    `json:"ref_code"`
	ExpiredAt time.Time `json:"expired_at"`
}
