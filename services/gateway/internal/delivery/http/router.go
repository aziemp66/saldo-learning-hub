package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// NewRouter builds the Gin engine with the full middleware chain and routes.
func NewRouter(h *Handler, log *zap.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(RequestID(), AccessLog(log), Recovery())

	// Liveness/readiness for compose healthchecks and orchestration.
	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ready"}) })

	v1 := r.Group("/api/v1")
	v1.Use(Auth()) // pass-through stub
	{
		users := v1.Group("/users")
		{
			users.POST("", h.CreateUser)
			users.GET("", h.ListUsers)
			users.GET("/:id", h.GetUser)
			users.PATCH("/:id", h.UpdateUser)
			users.DELETE("/:id", h.DeleteUser)
		}

		accounts := v1.Group("/accounts")
		{
			accounts.POST("", h.CreateAccount)
			accounts.GET("/:id", h.GetAccount)
			accounts.GET("/:id/balance", h.GetBalance)
			accounts.DELETE("/:id", h.DeleteAccount)
			accounts.GET("/by-user/:user_id", h.ListAccountsByUser)
		}

		ledger := v1.Group("/ledger")
		{
			ledger.POST("/entries", h.PostEntry) // Idempotency-Key header
			ledger.GET("/entries/:id", h.GetEntry)
		}

		exchange := v1.Group("/exchange")
		{
			exchange.POST("/quote", h.Quote)
			exchange.POST("", h.Convert) // Idempotency-Key header
		}
	}

	return r
}
