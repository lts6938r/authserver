package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

// Log 是包级别导出的 Logger 实例
var Log *logrus.Logger

func init() {
	Log = logrus.New()
	Log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	Log.SetOutput(os.Stdout)
	Log.SetLevel(logrus.DebugLevel)
}
