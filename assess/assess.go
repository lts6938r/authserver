package assess

import (
	"authserver/logger"
	"context"
	"time"
)


func AssessClients()  {
	
}

func StartAssessment(ctx context.Context) error {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Log.Info("Stopping assessment due to context cancellation")
			return nil
		case t := <-ticker.C:
			logger.Log.Infof("Starting assessment at %s", t.Format(time.RFC3339))
			 AssessClients()
			
			logger.Log.Info("Assessment completed")
		}
	}

}
