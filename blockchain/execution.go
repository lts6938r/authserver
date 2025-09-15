package blockchain

import (
	"authserver/logger"
	"fmt"
)


func QueryTrustScoreExecution(clientID string)(result string,err error) {
	const chaincodeName = "trustchaincode"
	contract, err := GetContract(chaincodeName)
	if err != nil {
		logger.Log.WithError(err).Error("Failed to get contract")
		return
	}
	res, err := contract.EvaluateTransaction("QueryTrustScore", clientID)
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


