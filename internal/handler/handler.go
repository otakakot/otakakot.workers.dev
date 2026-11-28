package handler

import (
	"database/sql"

	"github.com/syumai/workers-go/cloudflare/kv"
)

const sessionTTL = 86400

type Handler struct {
	db *sql.DB
	ns *kv.Namespace
}

func NewHandler(db *sql.DB, ns *kv.Namespace) *Handler {
	return &Handler{
		db: db,
		ns: ns,
	}
}
