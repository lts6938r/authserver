package test

import (
	"authserver/blockchain"
	"authserver/logger"
	"testing"
)

// TestTrustQuery 是一个测试函数，用于测试 TrustQuery() 函数
func TestTrustScoreQuery(t *testing.T) {
	result,err:=blockchain.QueryTrustScoreExecution("client_1")
	if err != nil {
		t.Errorf("QueryTrustScoreExecution failed: %v", err)
	}
	logger.Log.Info(result)

}