package main

import (
	"net/http"

	"github.com/napoleonrs22/go-microservice-with-db/internal/domain"
	"github.com/napoleonrs22/go-microservice-with-db/internal/infra"
	"github.com/napoleonrs22/go-microservice-with-db/internal/protocol/httpapi"
)

func builHTTPHadnler() http.Handler {

	idGen := infra.UUIDGenerator{}

	clock := infra.SystemClock{}
	systemClockService := domain.NewDatetimeService(clock)

	mux :=http.NewServeMux()
	mux.Handle("GET /",httpapi.CreateDatetimeHandler(systemClockService))

	var handler http.Handler = mux
	handler = httpapi.RequestIDMiddleware(idGen)(handler)

	return  handler
}

