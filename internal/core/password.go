package core

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	passwordHashIterations = 600000
	passwordSaltBytes      = 16
	passwordHashBytes      = 32
	maxPasswordIterations  = 2000000
	minPasswordLength      = 8
	maxPasswordLength      = 72
)

var ErrInvalidPassword = errors.New("password must be between 8 and 72 characters")

func ValidatePassword(password string) error {
	length := utf8.RuneCountInString(password)
	if length < minPasswordLength || length > maxPasswordLength {
		return ErrInvalidPassword
	}
	return nil
}

func HashPassword(password string) (string, error) {
	salt := make([]byte, passwordSaltBytes)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	derived, err := pbkdf2.Key(sha256.New, password, salt, passwordHashIterations, passwordHashBytes)
	if err != nil {
		return "", err
	}

	return "pbkdf2$sha256$" + strconv.Itoa(passwordHashIterations) + "$" +
		base64.StdEncoding.EncodeToString(salt) + "$" +
		base64.StdEncoding.EncodeToString(derived), nil
}

func VerifyPassword(encodedHash, password string) bool {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 5 || parts[0] != "pbkdf2" || parts[1] != "sha256" {
		return false
	}

	iterations, err := strconv.Atoi(parts[2])
	if err != nil || iterations <= 0 || iterations > maxPasswordIterations {
		return false
	}

	salt, err := base64.StdEncoding.DecodeString(parts[3])
	if err != nil || len(salt) != passwordSaltBytes {
		return false
	}
	expected, err := base64.StdEncoding.DecodeString(parts[4])
	if err != nil || len(expected) != passwordHashBytes {
		return false
	}

	actual, err := pbkdf2.Key(sha256.New, password, salt, iterations, passwordHashBytes)
	if err != nil {
		return false
	}

	return subtle.ConstantTimeCompare(actual, expected) == 1
}
