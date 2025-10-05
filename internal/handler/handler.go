package handler

import (
	service "github.com/KostyShatovGO/wallet-app/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type OperationRequest struct {
	WalletID      uuid.UUID `json:"walletId"`
	OperationType string    `json:"operationType"`
	Amount        int64     `json:"amount"`
}

// Alias service interface for handler package
type WalletService = service.WalletService

// Stub handlers to satisfy router construction in tests
func CreateWalletHandler(svc WalletService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req OperationRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "invalid JSON"})
			return
		}
		err := svc.PerformOperation(req.WalletID, req.OperationType, req.Amount)
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, gin.H{"status": "success"})
	}
}
func GetBalanceHandler(svc WalletService) gin.HandlerFunc {
	return func(c *gin.Context) {

	}
}

func NewRouter(svc WalletService) *gin.Engine {
	r := gin.Default()
	r.Use(gin.Recovery())
	r.POST("/api/v1/wallet", CreateWalletHandler(svc))
	r.GET("/api/v1/wallets/:id", GetBalanceHandler(svc))
	return r
}
