package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"time"
)

func GenerateState() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		log.Fatal(err)
	}
	return base64.URLEncoding.EncodeToString(b)
}

func GenerateSessionID() string {
	return fmt.Sprintf("sess-%d", time.Now().UnixNano())
}
