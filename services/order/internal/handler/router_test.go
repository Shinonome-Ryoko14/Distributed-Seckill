package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Shinonome-Ryoko14/Distributed-Seckill/internal/errs"
)

func TestHealthz(t *testing.T) {
	req := httptest.NewRequestWithContext(context.Background(),
		http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	NewRouter(NewOrderHandler(&fakeOrderService{})).ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}

	var resp struct {
		Code    errs.Code `json:"code"`
		Message string    `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.Code != errs.CodeOK {
		t.Fatalf("code = %d, want %d", resp.Code, errs.CodeOK)
	}
	if resp.Message != "ok" {
		t.Fatalf("message = %q, want %q", resp.Message, "ok")
	}
}
