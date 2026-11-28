package handler

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"uuid"

	"github.com/otakakot/otakakot.workers.dev/internal/api"
	"github.com/otakakot/otakakot.workers.dev/internal/core"
	"github.com/otakakot/otakakot.workers.dev/internal/database"
)

// POST /signup
func (hdl *Handler) Signup(ctx context.Context, request api.SignupRequestObject) (api.SignupResponseObject, error) {
	if request.Body == nil {
		return api.Signup400JSONResponse{Message: "session_id, code and password are required"}, nil
	}
	if !core.ValidateSignupSessionID(request.Body.SessionId) {
		return api.Signup400JSONResponse{Message: "invalid session_id"}, nil
	}
	if !core.ValidateSignupCode(request.Body.Code) {
		return api.Signup400JSONResponse{Message: "code must contain exactly 6 digits"}, nil
	}
	if err := core.ValidatePassword(request.Body.Password); err != nil {
		return api.Signup400JSONResponse{Message: err.Error()}, nil
	}
	queries := database.New(hdl.db)
	session, err := queries.FindActiveSignupSession(ctx, request.Body.SessionId)
	if errors.Is(err, sql.ErrNoRows) {
		return api.Signup401JSONResponse{Message: "invalid or expired signup session"}, nil
	}
	if err != nil {
		return api.SignupdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to find signup session"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	if session.Attempts >= core.MaxSignupAttempts {
		return api.Signup429JSONResponse{Message: "too many invalid signup codes"}, nil
	}

	result, err := queries.IncrementSignupSessionAttempt(ctx, request.Body.SessionId)
	if err != nil {
		return api.SignupdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to update signup session"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return api.SignupdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to update signup session"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	if updated == 0 {
		return api.Signup429JSONResponse{Message: "too many invalid signup codes"}, nil
	}

	if !core.VerifySignupCode(request.Body.Code, session.Code) {
		if session.Attempts+1 >= core.MaxSignupAttempts {
			return api.Signup429JSONResponse{Message: "too many invalid signup codes"}, nil
		}
		return api.Signup401JSONResponse{Message: "invalid signup code"}, nil
	}

	hashedPassword, err := core.HashPassword(request.Body.Password)
	if err != nil {
		return api.SignupdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to hash password"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	userID := uuid.NewV4().String()
	result, err = queries.InsertUser(ctx, database.InsertUserParams{
		UserID:         userID,
		Email:          session.Email,
		HashedPassword: hashedPassword,
	})
	if err != nil {
		return api.SignupdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to create user"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	created, err := result.RowsAffected()
	if err != nil {
		return api.SignupdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to create user"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	if created == 0 {
		_, findErr := queries.FindUserByEmail(ctx, session.Email)
		if findErr == nil {
			return api.Signup409JSONResponse{Message: "email already registered"}, nil
		}
		if !errors.Is(findErr, sql.ErrNoRows) {
			return api.SignupdefaultJSONResponse{
				Body:       api.ErrorResponse{Message: "failed to create user"},
				StatusCode: http.StatusInternalServerError,
			}, nil
		}
		return api.SignupdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to create user"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	if err := queries.ConsumeSignupSession(ctx, request.Body.SessionId); err != nil {
		// The unique email constraint prevents duplicate users even if consuming fails.
		slog.Error("failed to consume signup session")
	}

	return api.Signup201JSONResponse{UserId: userID}, nil
}
