package handler

import (
	"authserver/logger"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DeviceInfo struct {
	PublicKey   string `json:"public_key"`
	DeviceID    string `json:"device_id"`
	DeviceStatus string `json:"device_status"`
}
// --- 设备注册处理函数 ---
func DeviceRegisterHandler(c *gin.Context) {
	var requestInfo struct {
		PublicKey  string `json:"public_key"`
		DeviceID   string `json:"device_id"`
	}
	
	// 绑定 JSON 请求体
	if err := c.ShouldBindJSON(&requestInfo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid register request body format"})
		logger.Log.WithError(err).Error("Failed to bind JSON request body")
		return
	}

	c.JSON(200, gin.H{"message": "Device registered successfully"})
}

// --- 设备激活处理函数 ---
func DeviceActivateHandler(c *gin.Context) {

}

// --- 设备初始认证处理函数 ---
func DeviceInitialAuthentication(c *gin.Context) {

}

// --- 设备持续认证处理函数 ---
func DeviceContinuousAuthentication(c *gin.Context) {

}