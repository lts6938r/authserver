package main

import (
	"crypto/sha256"
	"fmt"
	"time"

	"github.com/herumi/bls-go-binary/bls"
)

// main 函数模拟多个设备对同一消息进行签名和验证
func main() {
    // 初始化 BLS 库
    if err := bls.Init(bls.BLS12_381); err != nil {
        fmt.Printf("初始化 BLS 失败: %v\n", err)
        return
    }

    // 假设的共享消息
    sharedMessage := "This is a shared status update from all devices."
    // 对共享消息进行哈希
    messageHash := sha256.Sum256([]byte(sharedMessage))

    // 定义设备数量
    const n = 1
    secretKeys := make([]bls.SecretKey, n)
    publicKeys := make([]bls.PublicKey, n) // 公钥数组改为指针
    signatures := make([]bls.Sign, n) // 签名数组改为指针

    // 为每个设备生成密钥对并对同一消息进行签名
    for i := 0; i < n; i++ {
        secretKeys[i].SetByCSPRNG()
        publicKeys[i] = *secretKeys[i].GetPublicKey()
        // 所有设备都对相同的哈希进行签名
        signatures[i] = *secretKeys[i].SignHash(messageHash[:])
    }
    fmt.Printf("已生成 %d 个签名，每个签名对应相同消息。\n", n)


    // 2. 聚合所有签名
    var aggSignature bls.Sign
    aggSignature.Add(&signatures[0])
    for i := 1; i < n; i++ {
        aggSignature.Add(&signatures[i])
    }
    fmt.Printf("聚合签名: %s\n", aggSignature.SerializeToHexStr())

    // 3. 验证聚合签名
    // 使用 aggSignature.FastAggregateVerify 方法，它专用于验证聚合签名
    // 只需要公钥和消息哈希
    startTime := time.Now()
    isValid := aggSignature.FastAggregateVerify(publicKeys, messageHash[:])
    endTime := time.Now()
    fmt.Printf("验证时间: %v\n", endTime.Sub(startTime))

    // ======================================================================

    fmt.Printf("验证聚合签名，结果: %v\n", isValid)
}