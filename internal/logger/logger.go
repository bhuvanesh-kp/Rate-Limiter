package logger

import "go.uber.org/zap"

var Logger *zap.Logger

func InitLogger(env string) {
	var err error

	switch env {
	case "prod":
		Logger, err = zap.NewProduction()
	default:
		Logger, err = zap.NewDevelopment()
	}

	if err != nil {
		panic("Logger not initialzed with error: " + err.Error())
	}
}

func Sync() {
	if Logger != nil {
		_ = Logger.Sync()
	}
}
