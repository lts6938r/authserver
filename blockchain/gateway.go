package blockchain

import (
	"authserver/logger"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"sync"
	"time"

	"github.com/hyperledger/fabric-gateway/pkg/client"
	"github.com/hyperledger/fabric-gateway/pkg/identity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

var (
	gatewayInstance *client.Gateway
	once            sync.Once
	gatewayErr      error
	connectionInstance      *grpc.ClientConn
)

const (
	mspID         = "Org1MSP"
	tlsCertPath   = "/home/neo/authserver/config/ca.crt"
	peerEndpoint  = "192.168.126.131:7051"
	gatewayPeer   = "peer0.org1.example.com"
	certPath     = "/home/neo/authserver/config/testuser-msp/signcerts/cert.pem"
	keyPath      = "/home/neo/authserver/config/testuser-msp/keystore/"
	channelName   = "mychannel"
)


func GetCachedGateway() (*client.Gateway, error) {
	once.Do(func() {
		id, err := newIdentity(certPath, mspID)
		if err != nil {
			logger.Log.WithError(err).Error("Failed to create identity for Org1")
			gatewayErr = err
			return
		}

		signer, err := newSign(keyPath)
		if err != nil {
			logger.Log.WithError(err).Error("Failed to create signer for Org1")
			gatewayErr = err
			return
		}
		connectionInstance, err = newGrpcConnection(tlsCertPath, peerEndpoint, gatewayPeer)
		if err != nil {
			logger.Log.WithError(err).Error("Failed to create gRPC connection")
			return
		}
		gatewayInstance, err = client.Connect(
			id,
			client.WithSign(signer),
			client.WithClientConnection(connectionInstance),
			client.WithEvaluateTimeout(5*time.Second),
			client.WithEndorseTimeout(15*time.Second),
			client.WithSubmitTimeout(5*time.Second),
		)
		if err != nil {
			logger.Log.WithError(err).Error("Failed to connect to gateway for Org1")
			gatewayErr = err
			return
		}
		logger.Log.Info("Gateway instance initialized.")
	})
	return gatewayInstance, gatewayErr
}


func GetNetwork() (*client.Network, error) {
	gateway, err := GetCachedGateway()
	if err != nil {
		return nil, fmt.Errorf("failed to get cached gateway: %w", err)
	}
	network := gateway.GetNetwork(channelName)
	return network, nil
}
func GetContract(chaincodeName string) (*client.Contract, error) {
	network, err := GetNetwork()
	if err != nil {
		return nil, fmt.Errorf("failed to get network: %w", err)
	}
	contract := network.GetContract(chaincodeName)
	return contract, nil
}

func CloseGateway() {
	if connectionInstance != nil {
		connectionInstance.Close()
		connectionInstance = nil
		logger.Log.Info("Closing gRPC connection...")
	}
	if gatewayInstance != nil {
		gatewayInstance.Close()
		gatewayInstance = nil
		logger.Log.Info("Gateway instance closed.")

	}
}

// newGrpcConnection creates a gRPC connection to the peer.
func newGrpcConnection(tlsCertPath, peerEndpoint, gatewayPeer string) (*grpc.ClientConn, error) {
	certificate, err := loadCertificate(tlsCertPath)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to load TLS certificate")
		return nil, fmt.Errorf("failed to load TLS certificate: %w", err)
	}

	// Create a tls certificate pool
	certPool := x509.NewCertPool()
	certPool.AddCert(certificate)
	transportCredentials := credentials.NewClientTLSFromCert(certPool, gatewayPeer)

	return grpc.NewClient(fmt.Sprintf("dns:///%s", peerEndpoint), grpc.WithTransportCredentials(transportCredentials))
}

// newIdentity creates a client identity for this gateway connection using a certificate.
func newIdentity(certPath, mspID string) (*identity.X509Identity, error) {
	certificate, err := loadCertificate(certPath)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to load X509 certificate")
		return nil, fmt.Errorf("failed to load X509 certificate: %w", err)
	}

	return identity.NewX509Identity(mspID, certificate)
}

// newSign creates a function that returns a signature that allows the gateway to authenticate the gateway client message.
func newSign(keyPath string) (identity.Sign, error) {
	files, err := os.ReadDir(keyPath)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to read private key directory")
		return nil, fmt.Errorf("failed to read private key directory: %w", err)
	}
	privateKeyPath := path.Join(keyPath, files[0].Name())
	privateKey, err := loadPrivateKey(privateKeyPath)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to load private key")
		return nil, fmt.Errorf("failed to load private key: %w", err)
	}

	sign, err := identity.NewPrivateKeySign(privateKey)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to create signer")
		return nil, fmt.Errorf("failed to create signer: %w", err)
	}
	return sign, nil
}

func loadCertificate(filename string) (*x509.Certificate, error) {
	certificatePEM, err := os.ReadFile(filename)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to read certificate file")
		return nil, fmt.Errorf("failed to read certificate file: %w", err)
	}
	return identity.CertificateFromPEM(certificatePEM)
}

func loadPrivateKey(filename string) (any, error) {
	privateKeyPEM, err := os.ReadFile(filename)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to read private key file")
		return nil, fmt.Errorf("failed to read private key file: %w", err)
	}
	return identity.PrivateKeyFromPEM(privateKeyPEM)
}
func formatJSON(data []byte) string {
        var result any
        if err := json.Unmarshal(data, &result); err != nil {
                logger.Log.WithError(err).Error("Failed to unmarshal JSON data")
                return string(data)
        }
        formatted, _ := json.MarshalIndent(result, "", "  ")
        return string(formatted)
}
