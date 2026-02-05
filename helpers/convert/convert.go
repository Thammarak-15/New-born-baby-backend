package helper

import (
	"strconv"
)

func ConvertSToF(val string) float64 {
	float, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return 0
	}

	return float
}

func ConvertFToS(val float64) string {
	return strconv.FormatFloat(val, 'f', -1, 64)
}