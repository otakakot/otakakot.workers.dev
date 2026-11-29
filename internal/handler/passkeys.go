package handler

import (
	"context"
	"net/http"

	"github.com/otakakot/otakakot.workers.dev/internal/api"
	"github.com/otakakot/otakakot.workers.dev/internal/database"
)

// GET /passkeys
func (hdl *Handler) ListPasskeys(ctx context.Context, request api.ListPasskeysRequestObject) (api.ListPasskeysResponseObject, error) {
	if request.Params.Session == nil || *request.Params.Session == "" {
		return api.ListPasskeys401JSONResponse{Message: "unauthorized"}, nil
	}

	userID, err := hdl.ns.GetString("session:"+*request.Params.Session, nil)
	if err != nil || userID == "" || userID == "<null>" {
		return api.ListPasskeys401JSONResponse{Message: "unauthorized"}, nil
	}

	rows, err := database.New(hdl.db).ListPasskeysByUserID(ctx, userID)
	if err != nil {
		return api.ListPasskeysdefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to list passkeys"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	passkeys := make([]api.Passkey, 0, len(rows))
	for _, row := range rows {
		var lastUsedAt *string
		if row.LastUsedAt != "" {
			lastUsedAt = &row.LastUsedAt
		}
		passkeys = append(passkeys, api.Passkey{
			Id:           row.ID,
			CredentialId: row.CredentialID,
			Name:         row.Name,
			CreatedAt:    row.CreatedAt,
			LastUsedAt:   lastUsedAt,
		})
	}

	return api.ListPasskeys200JSONResponse{Passkeys: passkeys}, nil
}

// DELETE /passkeys/{id}
func (hdl *Handler) DeletePasskey(ctx context.Context, request api.DeletePasskeyRequestObject) (api.DeletePasskeyResponseObject, error) {
	if request.Params.Session == nil || *request.Params.Session == "" {
		return api.DeletePasskey401JSONResponse{Message: "unauthorized"}, nil
	}

	userID, err := hdl.ns.GetString("session:"+*request.Params.Session, nil)
	if err != nil || userID == "" || userID == "<null>" {
		return api.DeletePasskey401JSONResponse{Message: "unauthorized"}, nil
	}

	result, err := database.New(hdl.db).DeletePasskeyByIDAndUserID(ctx, database.DeletePasskeyByIDAndUserIDParams{
		ID:     request.Id.String(),
		UserID: userID,
	})
	if err != nil {
		return api.DeletePasskeydefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to delete passkey"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return api.DeletePasskeydefaultJSONResponse{
			Body:       api.ErrorResponse{Message: "failed to delete passkey"},
			StatusCode: http.StatusInternalServerError,
		}, nil
	}
	if deleted == 0 {
		return api.DeletePasskey404JSONResponse{Message: "passkey not found"}, nil
	}

	return api.DeletePasskey204Response{}, nil
}
