package handler

import (
	"authserver/utils"
	"time"

	"github.com/herumi/bls-go-binary/bls"
)

// 认证请求的封装
type AuthRequest struct {
    PublicKey bls.PublicKey
    Signature bls.Sign
    MessageHash []byte
    // 用于通知客户端验证结果的通道
    ResultChan chan<- bool
}

// 认证队列
var authQueue chan *AuthRequest

// 批处理的阈值
const batchSize = 100


// batchVerifier 是一个后台协程，负责批量处理认证请求
func BatchVerifier() {
    // 假设您已经实现了 splitVerifyAggregateHashes 函数
    // 该函数用于对多个独立的签名进行批量验证
    
    // 初始化 BLS 库和预计算
    utils.InitQcoeff()

    requests := make([]*AuthRequest, 0, batchSize)
    ticker := time.NewTicker(1 * time.Second) // 设置超时时间
    defer ticker.Stop()

    for {
        select {
        case req := <-authQueue:
            requests = append(requests, req)
            if len(requests) >= batchSize {
                processBatch(requests)
                requests = make([]*AuthRequest, 0, batchSize)
            }
        case <-ticker.C:
            if len(requests) > 0 {
                processBatch(requests)
                requests = make([]*AuthRequest, 0, batchSize)
            }
        }
    }
}

// processBatch 封装了 BLS 批量验证的逻辑
func processBatch(requests []*AuthRequest) {
    if len(requests) == 0 {
        return
    }

    // 提取所有请求的公钥、签名和消息哈希
    publicKeys := make([]bls.PublicKey, len(requests))
    signatures := make([]bls.Sign, len(requests))
    messageHashes := make([][]byte, len(requests))

    for i, req := range requests {
        publicKeys[i] = req.PublicKey
        signatures[i] = req.Signature
        messageHashes[i] = req.MessageHash
    }

    // 将所有签名聚合为一个，以便使用聚合验证函数
    // 注意：聚合验证用于验证多个签名者对同一消息的签名
    // 批量验证用于验证多个签名者对不同消息的签名
    // 我们需要一个可以同时处理多公钥和多消息的批量验证函数
    // 这里我们假设 splitVerifyAggregateHashes 是用于聚合签名的
    var aggSig bls.Sign
    aggSig.Aggregate(signatures)

    // 调用 BLS 批量验证函数
    isValid := utils.SplitVerifyAggregateHashes(&aggSig, publicKeys, messageHashes)

    // 根据验证结果通知所有请求
    for _, req := range requests {
        req.ResultChan <- isValid
    }
}