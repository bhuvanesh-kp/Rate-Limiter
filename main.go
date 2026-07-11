package main

import (
	logger "load-balancer/internal/logger"
	"os"
)

func main() {
	logger.InitLogger(os.Getenv("LOG_ENV"))
	defer logger.Sync()
}
