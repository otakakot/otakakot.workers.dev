package handler

import (
	"context"
	"net/http"

	"github.com/otakakot/otakakot.workers.dev/internal/api"
)

// POST /signout
func (hdl *Handler) Signout(ctx context.Context, request api.SignoutRequestObject) (api.SignoutResponseObject, error) {
	if request.Params.Session != nil && *request.Params.Session != "" {
		_ = hdl.ns.Delete("session:" + *request.Params.Session)
	}

	cleared := (&http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteNoneMode,
		MaxAge:   -1,
	}).String()

	return api.Signout204Response{
		Headers: api.Signout204ResponseHeaders{SetCookie: &cleared},
	}, nil
}
