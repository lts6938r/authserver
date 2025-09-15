package handler

import (
	"authserver/blockchain"
	"authserver/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TrustInfo struct {
	ClientID     string  `json:"clientID" binding:"required"`
	BehaviorScore float64 `json:"behaviorScore" binding:"required,gt=0"`
	InteractionScore float64 `json:"interactionScore" binding:"required,gt=0"`
	ResourceScore float64 `json:"resourceScore" binding:"required,gt=0"`
}

func TrustScoreHandler(c *gin.Context) {
	var trust TrustInfo

	// 绑定 JSON 数据到结构体
	// c.BindJSON() 会自动检查 Content-Type，并解析 JSON
	if err := c.ShouldBindJSON(&trust); err != nil {
		// 如果绑定失败，返回 400 状态码和错误信息
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		logger.Log.WithError(err).Error("Failed to bind JSON request body")
		return
	}
	blockchain.UpdateTrustScoreExecution(trust.ClientID, trust.BehaviorScore, trust.InteractionScore, trust.ResourceScore)
	c.JSON(http.StatusOK, gin.H{
		"message": "Trust data received successfully!",
		"data":    trust,
	})

}