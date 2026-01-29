package handler

import (
	"encoding/json"
	"net/http"

	"github.com/hoanganh.p/go-ci-cd-health/internal/version"
)

type HealthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"build_time"`
}

func Health() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp := HealthResponse{
			Status:    "ok",
			Version:   version.Version,
			Commit:    version.Commit,
			BuildTime: version.BuildTime,
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}
