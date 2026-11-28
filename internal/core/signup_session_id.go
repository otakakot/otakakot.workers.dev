package core

import "uuid"

const SignupSessionTTL = 10 * 60

func ValidateSignupSessionID(sessionID string) bool {
	parsed, err := uuid.Parse(sessionID)
	return err == nil &&
		parsed.String() == sessionID &&
		parsed[6]>>4 == 4 &&
		parsed[8]&0xc0 == 0x80
}

func GenerateSignupSessionID() string {
	return uuid.NewV4().String()
}
