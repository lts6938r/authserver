package blockchain

import (
	"authserver/logger"
	"context"
	"fmt"
)

func StartChaincodeEventListening(ctx context.Context) error {
	logger.Log.Info("Starting chaincode event listening...")
	const chaincodeName = "paramchaincode"
	network, err := GetNetwork()
	if err != nil {
		logger.Log.WithError(err).Error("Failed to get network")
		return fmt.Errorf("failed to get network: %w", err)
	}
	events, err := network.ChaincodeEvents(ctx, chaincodeName)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to get chaincode events")
		return fmt.Errorf("failed to start chaincode event listening: %w", err)
	}
	
	for {
		select {
		case <-ctx.Done():
			logger.Log.Info("Stopping chaincode event listening...")
			return nil
		case event, ok := <-events:
			logger.Log.Infof("Received chaincode event: %s\n", event.EventName)
			if !ok {
				logger.Log.Info("Chaincode event channel closed")
				return nil
			}
			switch event.EventName {
			case "CreateOrUpdateParameter":
				logger.Log.Infof("--> Chaincode event received: %s\n", event.EventName)
				


			default:
				logger.Log.Infof("--> Unknown chaincode event received: %s\n", event.EventName)
			}
		}
	}
}
