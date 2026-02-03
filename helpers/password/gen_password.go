package helper

import (
	"math/rand"
	"time"
)

func GenPassword() string {
	random := RandomString(10)
	return random
}

func RandomString(n int) string {
	rand.Seed(time.Now().UnixNano())
	digits := "0123456789"
	upper := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	lower := "abcdefghijklmnopqrstuvwxyz"
	all := upper + lower + digits

	buf := make([]byte, n)

	buf[0] = digits[rand.Intn(len(digits))]
	buf[1] = upper[rand.Intn(len(upper))]
	buf[2] = lower[rand.Intn(len(lower))]

	for i := 3; i < n; i++ {
		buf[i] = all[rand.Intn(len(all))]
	}

	rand.Shuffle(len(buf), func(i, j int) {
		buf[i], buf[j] = buf[j], buf[i]
	})

	str := string(buf)
	return str
}
