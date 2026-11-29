package main

import (
	"database/sql"
	"net/http"

	"github.com/syumai/workers-go"
	_ "github.com/syumai/workers-go/cloudflare/d1"
	"github.com/syumai/workers-go/cloudflare/kv"

	"github.com/otakakot/otakakot.workers.dev/internal/api"
	"github.com/otakakot/otakakot.workers.dev/internal/handler"
	"github.com/otakakot/otakakot.workers.dev/internal/middleware"
)

func main() {
	db, err := sql.Open("d1", "DB")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	ns, err := kv.NewNamespace("KV")
	if err != nil {
		panic(err)
	}

	hdl := handler.NewHandler(db, ns)
	srv := api.NewStrictHandlerWithOptions(hdl, nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  middleware.RequestErrorHandler,
		ResponseErrorHandlerFunc: middleware.ResponseErrorHandler,
	})
	http.Handle("/", middleware.MaxBodySize(1<<20)(middleware.CORS()(api.HandlerWithOptions(srv, api.StdHTTPServerOptions{
		ErrorHandlerFunc: middleware.RequestErrorHandler,
	}))))
	workers.Serve(nil) // use http.DefaultServeMux
}
