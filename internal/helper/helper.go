package helper

import (
	"crypto/rand"
	"encoding/base64"
	"os"
)

func CurrentDir() string {
	current, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	return current
}

func IDGenerator() string {
	length := 6
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}

	return base64.RawURLEncoding.EncodeToString(b)[:length]
}
