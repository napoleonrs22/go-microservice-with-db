package main

import (
	"net/http"

	"github.com/napoleonrs22/go-microservice-with-db/internal/infra"
	"github.com/napoleonrs22/go-microservice-with-db/internal/protocol/httpapi"
)

func builHTTPHadnler() http.Handler {

	idGen := infra.UUIDGenerator{}

	mux :=http.NewServeMux()

	var handler http.Handler = mux
	handler = httpapi.RequestIDMiddleware(idGen)(handler)

	return  handler
}

