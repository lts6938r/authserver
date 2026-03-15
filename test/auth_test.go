package test

import (
	"authserver/blockchain"
	"authserver/logger"
	"testing"
)

// TestAuthChaincode 是一个测试函数，用于测试 AuthChaincode() 函数
func TestAuthChaincode(t *testing.T) {
	result, err := blockchain.DeviceInfoQueryExecution("client_1")
	if err != nil {
		t.Errorf("DeviceInfoQueryExecution failed: %v", err)
	}
	logger.Log.Info(result)

}