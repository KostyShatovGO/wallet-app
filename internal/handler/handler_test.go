package handler

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type mockService struct{}

func (m *mockService) PerformOperation(walletID uuid.UUID, opType string, amount int64) error {
	return nil
}
func (m *mockService) GetBalance(walletID uuid.UUID) (int64, error) { return 100, nil }

func TestNewRouter(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := NewRouter(&mockService{})
	require.NotNil(t, r)
	require.Len(t, r.Routes(), 2)
}
