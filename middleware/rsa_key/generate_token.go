package rsakey

import (
	"crypto/rsa"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"

	"github.com/patcharp/golib/crypto"
	"golang.org/x/crypto/ssh"
)

func GenerateToken(privatekey, username, roleId string) (string, error) {

	timeNow := time.Now()
	priKey := []byte(privatekey)
	key, err := ssh.ParseRawPrivateKey(priKey)
	if err != nil {
		fmt.Println("err ssh => ", err)
		return "", err
	}
	claims := &jwt.MapClaims{
		"env":       os.Getenv("ENV"),
		"issued_at": timeNow.Unix(),
		"exp":       time.Now().Add(time.Hour * 1).Unix(),
		"username":  username,
		"role_id":   roleId,
	}

	return crypto.EncodeJWTAccessToken(claims, key.(*rsa.PrivateKey))
}
