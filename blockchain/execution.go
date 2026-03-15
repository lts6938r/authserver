package blockchain

import (
	"authserver/logger"
	"authserver/model"
	"fmt"
)


func QueryTrustScoreExecution(clientID string)(result string,err error) {
	const chaincodeName = "trustchaincode"
	contract, err := GetContract(chaincodeName)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to get contract")
		return
	}
	res, err := contract.EvaluateTransaction("QueryDevice", clientID)
	result = formatJSON(res)
	if err != nil {
		logger.Log.WithError(err).Errorf("Failed to evaluate transaction (QueryTrustScore for %s)", clientID)
		return "",err
	} 
	logger.Log.Infof("Query result for device '%s': %s\n", clientID, string(result))

	return result,err
}

func UpdateTrustScoreExecution(clientID string, behaviorScore, interactionScore, resourceScore float64) {
	const chaincodeName = "trustchaincode"
	contract, err := GetContract(chaincodeName)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to get contract")
		return
	}
	_, err = contract.SubmitTransaction("UpdateTrustScore", clientID, fmt.Sprintf("%.2f", behaviorScore), fmt.Sprintf("%.2f", interactionScore), fmt.Sprintf("%.2f", resourceScore))
	if err != nil {
		logger.Log.WithError(err).Errorf("Failed to submit transaction (UpdateTrustScore for %s)", clientID)
		return
	}
	logger.Log.Infof("Trust score for device '%s' updated successfully.\n", clientID)
}

func DeviceRegisterExecution(device model.DeviceInfo) error {
	const chaincodeName = "authchaincode"
	contract, err := GetContract(chaincodeName)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to get contract")
		return err
	}
	_, err = contract.SubmitTransaction("RegisterDevice", device.DeviceID, device.PublicKey, device.DeviceStatus, fmt.Sprintf("%d", device.RegisterTime))
	if err != nil {
		logger.Log.WithError(err).Errorf("Failed to submit transaction (RegisterDevice for %s)", device.DeviceID)
		return err
	}
	logger.Log.Infof("Device '%s' registered successfully.\n", device.DeviceID)
	return nil
}

func DeviceInfoQueryExecution(deviceID string) (string, error) {
	const chaincodeName = "authchaincode"
	contract, err := GetContract(chaincodeName)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to get contract")
		return "", err
	}
	res, err := contract.EvaluateTransaction("QueryDevice", deviceID)
	if err != nil {
		logger.Log.WithError(err).Errorf("Failed to evaluate transaction (QueryDevice for %s)", deviceID)
		return "", err
	}
	result := formatJSON(res)
	logger.Log.Infof("Query result for device '%s': %s\n", deviceID, string(result))
	return result, nil
}


