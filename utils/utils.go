package utils

import (
	"math/rand"
	"time"
)

const charset = "acbdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

const shortCodeLength = 6

func GenerateShortCode() string {

	rand.Seed(time.Now().UnixNano())

	shortCode := make([]byte, shortCodeLength)

	for i:= range shortCode {
		shortCode[i] = charset[rand.Intn(len(charset))]
	}

	return string(shortCode)
}