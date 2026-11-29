package handler

import (
	"context"
	"database/sql"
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

const attestationChallengePrefix = "passkey_att:"

// GET /passkeys/attestation
func (hdl *Handler) BeginPasskeyAttestation(
	ctx context.Context,
	request api.BeginPasskeyAttestationRequestObject,
) (api.BeginPasskeyAttestationResponseObject, error) {
	if request.Params.Session == nil || *request.Params.Session == "" {
		return api.BeginPasskeyAttestation401JSONResponse{Message: "unauthorized"}, nil
	}

	userID, err := hdl.ns.GetString("session:"+*request.Params.Session, nil)
	if err != nil || userID == "" || userID == "<null>" {
		return api.BeginPasskeyAttestation401JSONResponse{Message: "unauthorized"}, nil
	}

	wa, err := core.NewWebAuthn(request.Params.Origin)
	if err != nil {
		return api.BeginPasskeyAttestation400JSONResponse{Message: err.Error()}, nil
	}

	queries := database.New(hdl.db)
	user, err := queries.FindUserByID(ctx, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return api.BeginPasskeyAttestation401JSONResponse{Message: "unauthorized"}, nil
	}
	if err != nil {
		return api.BeginPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to find user"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	rawCreds, err := queries.ListPasskeyCredentialsByUserID(ctx, userID)
	if err != nil {
		return api.BeginPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to list passkeys"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	creds, err := core.UnmarshalCredentials(rawCreds)
	if err != nil {
		return api.BeginPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to load passkeys"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	passkeyUser := &core.PasskeyUser{
		ID:          user.ID,
		Email:       user.Email,
		Credentials: creds,
	}

	creation, session, err := wa.BeginRegistration(
		passkeyUser,
		webauthn.WithRegistrationOrigin(wa.Config.RPOrigins[0]),
		webauthn.WithExclusions(creds.CredentialDescriptors()),
	)
	if err != nil {
		return api.BeginPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to begin registration"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	rawSession, err := json.Marshal(session)
	if err != nil {
		return api.BeginPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to save attestation challenge"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	if err := hdl.ns.PutString(
		attestationChallengePrefix+session.Challenge,
		string(rawSession),
		&kv.PutOptions{ExpirationTTL: core.PasskeyChallengeTTL},
	); err != nil {
		return api.BeginPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to save attestation challenge"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	var resp api.BeginPasskeyAttestation200JSONResponse
	rawOptions, err := json.Marshal(creation.Response)
	if err != nil || json.Unmarshal(rawOptions, &resp) != nil {
		return api.BeginPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to encode attestation options"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	if resp.ExcludeCredentials == nil {
		resp.ExcludeCredentials = []api.PublicKeyCredentialDescriptor{}
	}

	return resp, nil
}

// POST /passkeys/attestation
func (hdl *Handler) FinishPasskeyAttestation(
	ctx context.Context,
	request api.FinishPasskeyAttestationRequestObject,
) (api.FinishPasskeyAttestationResponseObject, error) {
	if request.Params.Session == nil || *request.Params.Session == "" {
		return api.FinishPasskeyAttestation401JSONResponse{Message: "unauthorized"}, nil
	}

	userID, err := hdl.ns.GetString("session:"+*request.Params.Session, nil)
	if err != nil || userID == "" || userID == "<null>" {
		return api.FinishPasskeyAttestation401JSONResponse{Message: "unauthorized"}, nil
	}

	if request.Body == nil {
		return api.FinishPasskeyAttestation400JSONResponse{Message: "attestation credential is required"}, nil
	}

	name, err := core.ValidatePasskeyName(request.Body.Name)
	if err != nil {
		return api.FinishPasskeyAttestation400JSONResponse{Message: err.Error()}, nil
	}

	bodyBytes, err := json.Marshal(request.Body)
	if err != nil {
		return api.FinishPasskeyAttestation400JSONResponse{Message: "invalid attestation payload"}, nil
	}

	parsed, err := protocol.ParseCredentialCreationResponseBytes(bodyBytes)
	if err != nil {
		return api.FinishPasskeyAttestation400JSONResponse{Message: "invalid passkey attestation"}, nil
	}

	challengeKey := attestationChallengePrefix + parsed.Response.CollectedClientData.Challenge
	rawSession, err := hdl.ns.GetString(challengeKey, nil)
	_ = hdl.ns.Delete(challengeKey)
	if err != nil || rawSession == "" || rawSession == "<null>" {
		return api.FinishPasskeyAttestation401JSONResponse{Message: "invalid or expired attestation challenge"}, nil
	}

	var session webauthn.SessionData
	if err := json.Unmarshal([]byte(rawSession), &session); err != nil || string(session.UserID) != userID {
		return api.FinishPasskeyAttestation401JSONResponse{Message: "invalid or expired attestation challenge"}, nil
	}

	wa, err := core.NewWebAuthn(&session.Origin)
	if err != nil {
		return api.FinishPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to initialize webauthn"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	cred, err := wa.CreateCredential(&core.PasskeyUser{ID: userID}, session, parsed)
	if err != nil {
		return api.FinishPasskeyAttestation400JSONResponse{Message: "invalid passkey attestation"}, nil
	}

	credJSON, err := json.Marshal(cred)
	if err != nil {
		return api.FinishPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to serialize passkey"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	passkeyID := uuid.NewV4().String()
	credentialID := base64.RawURLEncoding.EncodeToString(cred.ID)
	queries := database.New(hdl.db)
	result, err := queries.InsertPasskey(ctx, database.InsertPasskeyParams{
		ID:           passkeyID,
		UserID:       userID,
		CredentialID: credentialID,
		Credential:   string(credJSON),
		Name:         name,
	})
	if err != nil {
		return api.FinishPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to save passkey"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	created, err := result.RowsAffected()
	if err != nil {
		return api.FinishPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to save passkey"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	if created == 0 {
		return api.FinishPasskeyAttestation409JSONResponse{Message: "passkey already registered"}, nil
	}

	saved, err := queries.FindPasskeyByID(ctx, passkeyID)
	if err != nil {
		return api.FinishPasskeyAttestationdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to load passkey"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	var lastUsedAt *string
	if saved.LastUsedAt != "" {
		lastUsedAt = &saved.LastUsedAt
	}

	return api.FinishPasskeyAttestation201JSONResponse{
		Id:           saved.ID,
		CredentialId: credentialID,
		Name:         saved.Name,
		CreatedAt:    saved.CreatedAt,
		LastUsedAt:   lastUsedAt,
	}, nil
}
