package utils

import (
	"authserver/logger"
	"crypto/rand"
	"encoding/hex"
	"fmt" 

	"github.com/google/uuid"
)

func GenerateNonce(length int) (string, error) {
	if length <= 0 {
		logger.Log.Error("Nonce length must be positive")
		return "", fmt.Errorf("nonce length must be positive")
	}

	nonceBytes := make([]byte, length)
	_, err := rand.Read(nonceBytes)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to generate nonce")
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	return hex.EncodeToString(nonceBytes), nil
}

func GenerateSalt(length int) (string, error) {
	if length <= 0 {
		logger.Log.Error("Salt length must be positive")
		return "", fmt.Errorf("salt length must be positive")
	}

	saltBytes := make([]byte, length)
	_, err := rand.Read(saltBytes)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to generate salt")
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	return hex.EncodeToString(saltBytes), nil
}

func GenerateUUIDv4() (string, error) {
	// uuid.New() 默认生成一个 UUID v4 (随机数生成)
	newUUID, err := uuid.NewRandom() // NewRandom() 是 New() 的别名，更明确地表示随机性
	if err != nil {
		logger.Log.WithError(err).Error("Failed to generate UUID")
		return "", fmt.Errorf("failed to generate UUID: %w", err)
	}

	return newUUID.String(), nil // 将 UUID 对象转换为标准的字符串表示
}
