package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/napoleonrs22/go-microservice-with-db/internal/domain"
)


type datetimeResponse struct {
	Datetime string `json:"datetime"`
}

func CreateDatetimeHandler(dtService *domain.DatetimeService) http.HandlerFunc{

	return func(w http.ResponseWriter, r *http.Request) {
		unixSeconds := dtService.CurrentUnixSeconds()
		t := time.Unix(unixSeconds, 0).UTC()
		iso8601 := t.Format(time.RFC3339)

		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(datetimeResponse{Datetime: string(iso8601)})
	}
}