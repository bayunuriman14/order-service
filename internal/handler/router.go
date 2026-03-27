package handler

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, auth *AuthHandler, orders *OrderHandler, jobs *JobHandler) {
	r.POST("/api/auth/login", auth.Login)

	r.POST("/orders", orders.Create)
	r.GET("/orders/:id", orders.GetByID)

	r.POST("/jobs/settlement", jobs.StartSettlement)
	r.POST("/jobs/:id/cancel", jobs.Cancel)
	r.GET("/jobs/:id/download", jobs.DownloadCSV)
	r.GET("/jobs/:id", jobs.GetByID)
}
