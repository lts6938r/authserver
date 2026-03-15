package model

import "time"

// Parameter 存储参数的 UUID、内容、版本和时间戳
type Parameter struct {
	UUID      string `json:"uuid"`
	Content   string `json:"content"`
	Version   int    `json:"version"`
	Timestamp int64  `json:"timestamp"`
}

// Challenge 存储挑战和其过期时间
type Challenge struct {
	Challenge string
	ExpiresAt time.Time
}

type DeviceInfo struct {
	PublicKey   string `json:"public_key"`
	DeviceID    string `json:"device_id"`
	DeviceStatus string `json:"device_status"`
	RegisterTime int64 `json:"register_time"`
}
