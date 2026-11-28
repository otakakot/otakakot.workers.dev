package api

//go:generate go tool -modfile=../../tool/go.mod github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -generate types -o types.gen.go -package api ../../api/openapi.yaml
//go:generate go tool -modfile=../../tool/go.mod github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen -generate std-http,strict-server -o server.gen.go -package api ../../api/openapi.yaml
