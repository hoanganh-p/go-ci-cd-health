package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hoanganh.p/go-ci-cd-health/internal/config"
)

func TestHealthHandler(t *testing.T) {
	cfg := config.Config{
		Env:     "test",
		Version: "v1.0.0",
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler := Health(cfg)
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json response")
	}

	if resp["status"] != "ok" {
		t.Errorf("expected status ok")
	}
	if resp["version"] != "v1.0.0" {
		t.Errorf("expected version v1.0.0")
	}
	if resp["env"] != "test" {
		t.Errorf("expected env test")
	}
}
