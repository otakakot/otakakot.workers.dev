package handler

import (
	"context"
	"fmt"

	"github.com/syumai/workers-go/cloudflare/kv"

	"github.com/otakakot/otakakot.workers.dev/internal/api"
	"github.com/otakakot/otakakot.workers.dev/internal/database"
)

// GET /
func (hdl *Handler) Health(ctx context.Context, request api.HealthRequestObject) (api.HealthResponseObject, error) {
	if err := database.New(hdl.db).Ping(ctx); err != nil {
		return api.Health503TextResponse(err.Error()), nil
	}

	if hdl.ns == nil {
		return api.Health503TextResponse("KV is not configured"), nil
	}
	ns := hdl.ns

	const (
		key   = "health"
		value = "health"
	)

	if err := ns.PutString(key, value, &kv.PutOptions{ExpirationTTL: 60}); err != nil {
		return api.Health503TextResponse(err.Error()), nil
	}

	got, err := ns.GetString(key, nil)
	if err != nil {
		return api.Health503TextResponse(err.Error()), nil
	}

	if got != value {
		return api.Health503TextResponse(fmt.Sprintf("kv value mismatch: got %q, want %q", got, value)), nil
	}

	if err := ns.Delete(key); err != nil {
		return api.Health503TextResponse(err.Error()), nil
	}

	return api.Health200Response{}, nil
}
