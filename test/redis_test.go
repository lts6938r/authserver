package test

import (
	"authserver/utils"
	"context"
	"testing"
)


func TestRedis(t *testing.T) {
	ctx:=context.Background()
	utils.SetRedisContext(ctx)
	utils.SetDataToRedis("test_key", "test_value")
	value, err := utils.GetDataFromRedis("test_key")
	if err != nil {
		t.Errorf("GetDataFromRedis failed: %v", err)
	}
	if value != "test_value" {
		t.Errorf("Expected 'test_value', got '%s'", value)
	}
	utils.CloseRedis()
}