package main

import (
	"log"
	"net/http"

	"github.com/napoleonrs22/go-microservice-with-db/internal/domain"
	"github.com/napoleonrs22/go-microservice-with-db/internal/infra"
	"github.com/napoleonrs22/go-microservice-with-db/internal/infra/sqlite_clock"
	"github.com/napoleonrs22/go-microservice-with-db/internal/protocol/httpapi"
)

func builHTTPHadnler() http.Handler {

	idGen := infra.UUIDGenerator{}

	// clock := infra.SystemClock{}
	// systemClockService := domain.NewDatetimeService(clock)

	db ,err := sqlite_clock.Open("app.db")

	if err != nil {
		log.Fatal(err)
	}

	sqliteClock := sqlite_clock.NewSQLiteClock(db)
	sqliteClockService := domain.NewDatetimeService(sqliteClock)


	mux :=http.NewServeMux()
	mux.Handle("GET /",httpapi.CreateDatetimeHandler(sqliteClockService))

	var handler http.Handler = mux
	handler = httpapi.RequestIDMiddleware(idGen)(handler)

	return  handler
}

