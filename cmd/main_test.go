package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/KostyShatovGO/wallet-app/internal/handler"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type e2eMockSvc struct{}

func (m *e2eMockSvc) PerformOperation(_ uuid.UUID, _ string, _ int64) error { return nil }
func (m *e2eMockSvc) GetBalance(_ uuid.UUID) (int64, error)                 { return 100, nil }

func TestRouterE2E(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := handler.NewRouter(&e2eMockSvc{})

	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/wallets/00000000-0000-0000-0000-000000000000", nil)
	r.ServeHTTP(w1, req1)
	require.Equal(t, http.StatusOK, w1.Code)

	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/wallet", strings.NewReader(`{"walletId":"00000000-0000-0000-0000-000000000000","operationType":"DEPOSIT","amount":10}`))
	req2.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w2, req2)
	require.Equal(t, http.StatusOK, w2.Code)
}
