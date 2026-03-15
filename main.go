package main

import (
	"authserver/blockchain"
	"authserver/handler"
	"authserver/logger"
	"authserver/utils"
	"context"

	"github.com/gin-gonic/gin"
	ginprometheus "github.com/zsais/go-gin-prometheus"
)

func main() {
	
	ctx, cancel := context.WithCancel(context.Background())
	utils.SetRedisContext(ctx) 
	
	// go func() {
	// 	err = blockchain.StartChaincodeEventListening(ctx, gateway) // 启动区块链事件监听
	// 	if err != nil {
	// 		logger.Log.WithError(err).Error("Failed to start blockchain event listeners")
	// 	}
	// }()

	// go func() {
	// 	err = assess.StartAssessment(ctx) // 启动评估
	// 	if err != nil {
	// 		log.Fatalf("Failed to start assessment: %v", err)
	// 	}
	// }()

	defer blockchain.CloseGateway()        // 确保在程序结束时关闭 Gateway 实例
	defer utils.CloseRedis()				 // 确保在程序结束时关闭 Redis 连接
	defer ctx.Done()                       // 确保在程序结束时取消上下文
	defer cancel()                        // 确保在程序结束时取消事件监听

	router := gin.Default()
	p := ginprometheus.NewWithConfig(ginprometheus.Config{
		Subsystem: "gin",
	})
	p.Use(router)


	router.GET("/hello", func(c *gin.Context) {
		c.JSON(200, "Hello world!")
	})

	router.POST("/trust", handler.TrustScoreHandler)

	router.POST("/challenge", handler.DeviceChallengeGeneratorHandler)

	router.POST("/register/verify", handler.DeviceRegisterVerifyHandler)

	err := router.Run("0.0.0.0:8080") // Listen on port 8080
	logger.Log.Info("Server is running on port 8080")
	if err != nil {
		logger.Log.WithError(err).Fatal("Server failed to start")
	}	

}
