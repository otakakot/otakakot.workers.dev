package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/otakakot/otakakot.workers.dev/internal/api"
	"github.com/otakakot/otakakot.workers.dev/internal/core"
	"github.com/otakakot/otakakot.workers.dev/internal/database"
)

// POST /email
func (hdl *Handler) StartSignup(ctx context.Context, request api.StartSignupRequestObject) (api.StartSignupResponseObject, error) {
	if request.Body == nil {
		return api.StartSignup400JSONResponse{Message: "email is required"}, nil
	}

	email := core.NormalizeEmail(string(request.Body.Email))
	if !core.ValidateEmail(email) {
		return api.StartSignup400JSONResponse{Message: "invalid email"}, nil
	}

	queries := database.New(hdl.db)

	recent, err := queries.CountRecentSignupSessions(ctx, email)
	if err != nil {
		return api.StartSignupdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to prepare signup"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	if recent > 0 {
		return api.StartSignup429JSONResponse{Message: "please wait before requesting another code"}, nil
	}

	if err := queries.DeleteSignupSessionsByEmail(ctx, email); err != nil {
		return api.StartSignupdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to prepare signup"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	sessionID := core.GenerateSignupSessionID()

	code := core.GenerateSignupCode()

	if err := queries.InsertSignupSession(ctx, database.InsertSignupSessionParams{
		ID:    sessionID,
		Email: email,
		Code:  code,
	}); err != nil {
		return api.StartSignupdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to create signup session"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	// TODO: Send this code by email.
	slog.Info("signup code", "code", code)

	return api.StartSignup202JSONResponse{
		SessionId: sessionID,
		ExpiresIn: core.SignupSessionTTL,
	}, nil
}
