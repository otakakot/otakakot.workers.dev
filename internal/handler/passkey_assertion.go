package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"uuid"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/syumai/workers-go/cloudflare/kv"

	"github.com/otakakot/otakakot.workers.dev/internal/api"
	"github.com/otakakot/otakakot.workers.dev/internal/core"
	"github.com/otakakot/otakakot.workers.dev/internal/database"
)

const assertionChallengePrefix = "passkey_ass:"

// GET /passkeys/assertion
func (hdl *Handler) BeginPasskeyAssertion(
	_ context.Context,
	request api.BeginPasskeyAssertionRequestObject,
) (api.BeginPasskeyAssertionResponseObject, error) {
	wa, err := core.NewWebAuthn(request.Params.Origin)
	if err != nil {
		return api.BeginPasskeyAssertion400JSONResponse{Message: err.Error()}, nil
	}

	assertion, session, err := wa.BeginDiscoverableLogin(
		webauthn.WithLoginOrigin(wa.Config.RPOrigins[0]),
	)
	if err != nil {
		return api.BeginPasskeyAssertiondefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to begin assertion"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	rawSession, err := json.Marshal(session)
	if err != nil {
		return api.BeginPasskeyAssertiondefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to save assertion challenge"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	if err := hdl.ns.PutString(
		assertionChallengePrefix+session.Challenge,
		string(rawSession),
		&kv.PutOptions{ExpirationTTL: core.PasskeyChallengeTTL},
	); err != nil {
		return api.BeginPasskeyAssertiondefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to save assertion challenge"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	return api.BeginPasskeyAssertion200JSONResponse{
		Challenge:        session.Challenge,
		RpId:             assertion.Response.RelyingPartyID,
		Timeout:          assertion.Response.Timeout,
		UserVerification: string(assertion.Response.UserVerification),
	}, nil
}

// POST /passkeys/assertion
func (hdl *Handler) FinishPasskeyAssertion(
	ctx context.Context,
	request api.FinishPasskeyAssertionRequestObject,
) (api.FinishPasskeyAssertionResponseObject, error) {
	if request.Body == nil {
		return api.FinishPasskeyAssertion400JSONResponse{Message: "assertion credential is required"}, nil
	}

	bodyBytes, err := json.Marshal(request.Body)
	if err != nil {
		return api.FinishPasskeyAssertion400JSONResponse{Message: "invalid assertion payload"}, nil
	}

	parsed, err := protocol.ParseCredentialRequestResponseBytes(bodyBytes)
	if err != nil {
		return api.FinishPasskeyAssertion400JSONResponse{Message: "invalid passkey assertion"}, nil
	}

	challengeKey := assertionChallengePrefix + parsed.Response.CollectedClientData.Challenge
	rawSession, err := hdl.ns.GetString(challengeKey, nil)
	_ = hdl.ns.Delete(challengeKey)
	if err != nil || rawSession == "" || rawSession == "<null>" {
		return api.FinishPasskeyAssertion401JSONResponse{Message: "invalid or expired assertion challenge"}, nil
	}

	var session webauthn.SessionData
	if err := json.Unmarshal([]byte(rawSession), &session); err != nil {
		return api.FinishPasskeyAssertion401JSONResponse{Message: "invalid or expired assertion challenge"}, nil
	}

	wa, err := core.NewWebAuthn(&session.Origin)
	if err != nil {
		return api.FinishPasskeyAssertiondefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to initialize webauthn"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	queries := database.New(hdl.db)
	var passkeyID string

	user, cred, err := wa.ValidatePasskeyLogin(func(rawID, userHandle []byte) (webauthn.User, error) {
		credID := base64.RawURLEncoding.EncodeToString(rawID)
		row, err := queries.FindPasskeyByCredentialID(ctx, credID)
		if err != nil {
			return nil, err
		}
		if len(userHandle) > 0 && string(userHandle) != row.UserID {
			return nil, errors.New("userHandle mismatch")
		}
		var storedCred webauthn.Credential
		if err := json.Unmarshal([]byte(row.Credential), &storedCred); err != nil {
			return nil, err
		}
		passkeyID = row.ID
		return &core.PasskeyUser{
			ID:          row.UserID,
			Credentials: webauthn.Credentials{storedCred},
		}, nil
	}, session, parsed)
	if err != nil || cred.Authenticator.CloneWarning {
		return api.FinishPasskeyAssertion401JSONResponse{Message: "invalid passkey assertion"}, nil
	}

	updatedCredJSON, err := json.Marshal(cred)
	if err != nil {
		return api.FinishPasskeyAssertiondefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to serialize passkey"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	if err := queries.UpdatePasskeyCredential(ctx, database.UpdatePasskeyCredentialParams{
		Credential: string(updatedCredJSON),
		ID:         passkeyID,
	}); err != nil {
		return api.FinishPasskeyAssertiondefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to update passkey"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	userID := string(user.WebAuthnID())
	sessionID := uuid.NewV4().String()
	if err := hdl.ns.PutString("session:"+sessionID, userID, &kv.PutOptions{ExpirationTTL: sessionTTL}); err != nil {
		return api.FinishPasskeyAssertiondefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to create session"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	cookie := (&http.Cookie{
		Name:     "session",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteNoneMode,
		MaxAge:   sessionTTL,
	}).String()

	return api.FinishPasskeyAssertion200JSONResponse{
		Body:    api.SigninResponse{UserId: userID},
		Headers: api.FinishPasskeyAssertion200ResponseHeaders{SetCookie: &cookie},
	}, nil
}
