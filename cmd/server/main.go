package main

import (
	"websocket-chat/internal/wsserver"

	log "github.com/sirupsen/logrus"
)

const (
	addr = "localhost:8080"
)

func main() {
	wsServer := wsserver.New(addr)
	log.Info("Started ws server")

	if err := wsServer.Start(); err != nil {
		log.Errorf("Error with ws server: %v", err)
	}
}
