package handler

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"uuid"

	"github.com/syumai/workers-go/cloudflare/kv"

	"github.com/otakakot/otakakot.workers.dev/internal/api"
	"github.com/otakakot/otakakot.workers.dev/internal/core"
	"github.com/otakakot/otakakot.workers.dev/internal/database"
)

// POST /signin
func (hdl *Handler) Signin(ctx context.Context, request api.SigninRequestObject) (api.SigninResponseObject, error) {
	if request.Body == nil {
		return api.Signin400JSONResponse{Message: "email and password are required"}, nil
	}

	email := core.NormalizeEmail(string(request.Body.Email))

	user, err := database.New(hdl.db).FindUserByEmail(ctx, email)
	if errors.Is(err, sql.ErrNoRows) {
		return api.Signin401JSONResponse{Message: "invalid email or password"}, nil
	}
	if err != nil {
		return api.SignindefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to find user"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	if user.HashedPassword == "" || !core.VerifyPassword(user.HashedPassword, request.Body.Password) {
		return api.Signin401JSONResponse{Message: "invalid email or password"}, nil
	}
	userID := user.ID

	sessionID := uuid.NewV4().String()

	if err := hdl.ns.PutString("session:"+sessionID, userID, &kv.PutOptions{ExpirationTTL: sessionTTL}); err != nil {
		return api.SignindefaultJSONResponse{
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
	return api.Signin200JSONResponse{
		Body:    api.SigninResponse{UserId: userID},
		Headers: api.Signin200ResponseHeaders{SetCookie: &cookie},
	}, nil
}
