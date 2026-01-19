package time

import (
	"time"
)

func GetDurationUntilEndOfDay() time.Duration {
	now := time.Now()
	endOfDay := time.Date(
		now.Year(), now.Month(), now.Day(),
		23, 59, 59, 0, now.Location(),
	)
	return time.Until(endOfDay)
}
