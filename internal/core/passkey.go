package core

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/syumai/workers-go/cloudflare"
)

const (
	PasskeyChallengeTTL  = 300 // 5 minutes in seconds
	PasskeyTimeoutMS     = 300000
	PasskeyRPName        = "otakakot.workers.dev"
	MaxPasskeyNameLength = 100
)

var (
	ErrInvalidOrigin      = errors.New("origin not allowed")
	ErrInvalidPasskeyName = errors.New("passkey name must be 100 characters or fewer")
)

type PasskeyUser struct {
	ID          string
	Email       string
	Credentials webauthn.Credentials
}

func (u *PasskeyUser) WebAuthnID() []byte {
	return []byte(u.ID)
}

func (u *PasskeyUser) WebAuthnName() string {
	return u.Email
}

func (u *PasskeyUser) WebAuthnDisplayName() string {
	return u.Email
}

func (u *PasskeyUser) WebAuthnCredentials() []webauthn.Credential {
	return u.Credentials
}

func NewWebAuthn(requestOrigin *string) (*webauthn.WebAuthn, error) {
	if requestOrigin == nil || *requestOrigin == "" {
		return nil, ErrInvalidOrigin
	}

	origin := *requestOrigin
	allowed := false
	for p := range strings.SplitSeq(cloudflare.Getenv("CORS_ALLOW_ORIGINS"), ",") {
		if strings.TrimSpace(p) == origin {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, ErrInvalidOrigin
	}

	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" {
		return nil, ErrInvalidOrigin
	}
	return webauthn.New(&webauthn.Config{
		RPID:                  u.Hostname(),
		RPDisplayName:         PasskeyRPName,
		RPOrigins:             []string{origin},
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			RequireResidentKey: protocol.ResidentKeyRequired(),
			UserVerification:   protocol.VerificationRequired,
		},
		Timeouts: webauthn.TimeoutsConfig{
			Login: webauthn.TimeoutConfig{
				Enforce:    true,
				Timeout:    PasskeyTimeoutMS * time.Millisecond,
				TimeoutUVD: PasskeyTimeoutMS * time.Millisecond,
			},
			Registration: webauthn.TimeoutConfig{
				Enforce:    true,
				Timeout:    PasskeyTimeoutMS * time.Millisecond,
				TimeoutUVD: PasskeyTimeoutMS * time.Millisecond,
			},
		},
	})
}

func ValidatePasskeyName(name *string) (string, error) {
	if name == nil {
		return "", nil
	}
	trimmed := strings.TrimSpace(*name)
	if utf8.RuneCountInString(trimmed) > MaxPasskeyNameLength {
		return "", ErrInvalidPasskeyName
	}
	return trimmed, nil
}

func UnmarshalCredentials(raw []string) (webauthn.Credentials, error) {
	creds := make(webauthn.Credentials, 0, len(raw))
	for _, r := range raw {
		var c webauthn.Credential
		if err := json.Unmarshal([]byte(r), &c); err != nil {
			return nil, err
		}
		creds = append(creds, c)
	}
	return creds, nil
}
