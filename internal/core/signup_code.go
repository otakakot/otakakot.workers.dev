package core

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"math/big"
)

const (
	SignupCodeLength  = 6
	MaxSignupAttempts = 5
)

var ErrInvalidSignupCode = errors.New("signup code must contain exactly 6 digits")

func ValidateSignupCode(code string) bool {
	if len(code) != SignupCodeLength {
		return false
	}
	for i := range len(code) {
		if code[i] < '0' || code[i] > '9' {
			return false
		}
	}
	return true
}

func GenerateSignupCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		// Fail closed rather than returning an empty or predictable verification code.
		panic(err)
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func VerifySignupCode(code, expectedCode string) bool {
	return subtle.ConstantTimeCompare([]byte(code), []byte(expectedCode)) == 1
}
