package handler

import (
	"authserver/blockchain"
	"authserver/logger"
	"authserver/model"
	"authserver/utils"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/herumi/bls-go-binary/bls"
)


func DeviceChallengeGeneratorHandler(c *gin.Context) {
	var requestInfo struct {
		DeviceID   string `json:"device_id"`
		RequestType string `json:"request_type"`
	}
	if err := c.ShouldBindJSON(&requestInfo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid challenge request body format"})
		logger.Log.WithError(err).Error("Failed to bind JSON request body")
		return
	}
	challenge, err := utils.GenerateNonce(32)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate challenge"})
		logger.Log.WithError(err).Error("Failed to generate challenge")
		return
	}
	if(requestInfo.RequestType != "register" && requestInfo.RequestType != "authenticate") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request type"})
		logger.Log.Error("Invalid request type")
		return
	}
	switch requestInfo.RequestType {
	case "register":
		utils.SetDataToRedis("register_client:"+requestInfo.DeviceID, challenge)
	case "authenticate":
		utils.SetDataToRedis("auth_client:"+requestInfo.DeviceID, challenge)
	}
	c.JSON(200, gin.H{"message": "Challenge generated successfully", "challenge": challenge})
}

// --- 设备注册处理函数 ---
func DeviceRegisterVerifyHandler(c *gin.Context) {
	var requestInfo struct {
		PublicKey  string `json:"public_key"`
		DeviceID   string `json:"device_id"`
		Signature  string `json:"signature"`
		Timestamp  int64  `json:"timestamp"`
		Nonce      string `json:"nonce"`
	}
	if err := c.ShouldBindJSON(&requestInfo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid register request body format"})
		logger.Log.WithError(err).Error("Failed to bind JSON request body")
		return
	}
	storedChallenge, err := utils.GetDataFromRedis("register_client:" + requestInfo.DeviceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve challenge from Redis"})
		logger.Log.WithError(err).Error("Failed to retrieve challenge from Redis")
		return
	}
	if storedChallenge == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No challenge found for the given device ID"})
		logger.Log.Error("No challenge found for the given device ID")
		return
	}
	exist,err := utils.KeyExistsInRedis("nonce:"+requestInfo.Nonce)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check nonce existence"})
		logger.Log.WithError(err).Error("Failed to check nonce existence")
		return
	}
	if exist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nonce has already been used"})
		logger.Log.Error("Nonce has already been used")
		return
	}
	data := storedChallenge + fmt.Sprintf("||%d||%s", requestInfo.Timestamp, requestInfo.Nonce)
	if utils.GetCurrentTimestamp()-requestInfo.Timestamp > 300 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Request timestamp is too old"})
		logger.Log.Error("Request timestamp is too old")
		return
	}
	valid, err := utils.VerifyECDSASignature(requestInfo.PublicKey, data, requestInfo.Signature)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to verify signature"})
		logger.Log.WithError(err).Error("Failed to verify signature")
		return
	}
	if !valid {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Signature verification failed"})
		logger.Log.Error("Signature verification failed")
		return
	}
	deviceInfo := model.DeviceInfo{
		PublicKey:   requestInfo.PublicKey,
		DeviceID:    requestInfo.DeviceID,
		DeviceStatus: "registered",
		RegisterTime: utils.GetCurrentTimestamp(),
	}
	err = blockchain.DeviceRegisterExecution(deviceInfo)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register device on blockchain"})
		logger.Log.WithError(err).Error("Failed to register device on blockchain")
		return
	}
	c.JSON(200, gin.H{"message": "Device registered successfully", "device_info": deviceInfo})
}



// --- 设备初始认证处理函数 ---
func DeviceInitialAuthentication(c *gin.Context) {

}

// --- 设备持续认证处理函数 ---
func DeviceContinuousAuthentication(c *gin.Context) {
	var verifyInfo struct {
		DeviceID string `json:"device_id"`
		Response string `json:"response"`
		Timestamp int64  `json:"timestamp"`
		Nonce     string `json:"nonce"`
	}
	if err := c.ShouldBindJSON(&verifyInfo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid continuous authentication request body format"})
		logger.Log.WithError(err).Error("Failed to bind JSON request body")
		return
	}
	storedChallenge, err := utils.GetDataFromRedis("auth_client:" + verifyInfo.DeviceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve challenge from Redis"})
		logger.Log.WithError(err).Error("Failed to retrieve challenge from Redis")
		return
	}
	if storedChallenge == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No challenge found for the given device ID"})
		logger.Log.Error("No challenge found for the given device ID")
		return
	}
	exist,err := utils.KeyExistsInRedis("nonce:"+verifyInfo.Nonce)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check nonce existence"})
		logger.Log.WithError(err).Error("Failed to check nonce existence")
		return
	}
	if exist {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nonce has already been used"})
		logger.Log.Error("Nonce has already been used")
		return
	}
	data:= storedChallenge + fmt.Sprintf("||%d||%s", verifyInfo.Timestamp, verifyInfo.Nonce)
	verifyData := utils.CalculateHmacSha256(data, "123456")
	
	if verifyData != verifyInfo.Response {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Continuous authentication failed"})
		logger.Log.Error("Continuous authentication failed")
		return
	}
	if utils.GetCurrentTimestamp()-verifyInfo.Timestamp > 300 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Response timestamp is too old"})
		logger.Log.Error("Response timestamp is too old")
		return
	}
	
	c.JSON(200, gin.H{"message": "Device continuous authentication successful"})
}



func BatchDeviceAuthentication(c *gin.Context) {
	var responseInfo struct {
		DeviceIDs []string `json:"device_ids"`
		Responses []string `json:"responses"`
		Timestamps []int64  `json:"timestamps"`
		Nonces     []string `json:"nonces"`
	}
	if err := c.ShouldBindJSON(&responseInfo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid batch authentication request body format"})
		logger.Log.WithError(err).Error("Failed to bind JSON request body")
		return
	}
	var reqBody struct {
        PublicKey string `json:"publicKey"`
        Signature string `json:"signature"`
        MessageHash string `json:"messageHash"`
    }
    if err := c.ShouldBindJSON(&reqBody); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
        return
    }

    // 将字符串转换为 BLS 类型
    var pubKey bls.PublicKey
    var sig bls.Sign
    // ... 这里需要实现字符串到 BLS 类型的转换 ...
    pubKey.DeserializeHexStr(reqBody.PublicKey)
    sig.DeserializeHexStr(reqBody.Signature)

    // 2. 创建结果通道
    resultChan := make(chan bool)

    // 3. 将请求发送到队列
    authQueue <- &AuthRequest{
        PublicKey: pubKey,
        Signature: sig,
        MessageHash: []byte(reqBody.MessageHash),
        ResultChan: resultChan,
    }

    // 4. 等待验证结果
    // 这里使用 select + 超时，防止阻塞
    select {
    case isValid := <-resultChan:
        if isValid {
            c.JSON(http.StatusOK, gin.H{"message": "Authentication successful"})
        } else {
            c.JSON(http.StatusUnauthorized, gin.H{"message": "Authentication failed"})
        }
    case <-time.After(5 * time.Second): // 设置一个超时时间
        c.JSON(http.StatusRequestTimeout, gin.H{"error": "Authentication timed out"})
    }

}