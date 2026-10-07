package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func GenerateOTP() (string, error) {
	bytes := make([]byte, 4)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	number := uint32(bytes[0])<<24 |
		uint32(bytes[1])<<16 |
		uint32(bytes[2])<<8 |
		uint32(bytes[3])

	otp := fmt.Sprintf("%06d", number%1000000)

	return otp, nil
}

func HashOTP(otp string) string {
	hash := sha256.Sum256([]byte(otp))

	return hex.EncodeToString(hash[:])
}

func VerifyOTP(otp string, expectedHash string) bool {
	return HashOTP(otp) == expectedHash
}
