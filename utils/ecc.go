package utils

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"fmt"
	"math/big"
)

// ECDSASignature 存储签名的 r 和 s 值
type ECDSASignature struct {
	R, S *big.Int
}

// VerifyECDSASignature 使用公钥字符串验证签名
func VerifyECDSASignature(pubKeyBase64, message, signatureBase64 string) (bool, error) {
	// 1. 解码 Base64 公钥
	pubKeyBytes, err := base64.StdEncoding.DecodeString(pubKeyBase64)
	if err != nil {
		return false, fmt.Errorf("failed to decode public key: %v", err)
	}

	// 2. 解析公钥（假设是 DER 格式）
	pubKey, err := x509.ParsePKIXPublicKey(pubKeyBytes)
	if err != nil {
		return false, fmt.Errorf("failed to parse public key: %v", err)
	}

	// 3. 转换为 ECDSA 公钥
	ecdsaPubKey, ok := pubKey.(*ecdsa.PublicKey)
	if !ok {
		return false, fmt.Errorf("public key is not ECDSA")
	}

	// 4. 解码 Base64 签名
	sigBytes, err := base64.StdEncoding.DecodeString(signatureBase64)
	if err != nil {
		return false, fmt.Errorf("failed to decode signature: %v", err)
	}

	// 5. 解析签名（ASN.1 格式的 r 和 s）
	var sig ECDSASignature
	_, err = asn1.Unmarshal(sigBytes, &sig)
	if err != nil {
		return false, fmt.Errorf("failed to parse signature: %v", err)
	}

	// 6. 计算消息的哈希（通常使用 SHA-256）
	hash := sha256.Sum256([]byte(message))

	// 7. 验证签名
	valid := ecdsa.Verify(ecdsaPubKey, hash[:], sig.R, sig.S)
	if !valid {
		return false, fmt.Errorf("signature verification failed")
	}

	return true, nil
}