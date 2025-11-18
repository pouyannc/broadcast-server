package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type clientConnection struct {
	username string
	conn     *websocket.Conn
}

var allClientConnections []clientConnection

func handleConnect(w http.ResponseWriter, r *http.Request) {
	reqHeader := r.Header
	username := reqHeader.Get("X-Username")
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.Close()
	log.Printf("Connection from %s at addr: %v\n", username, conn.RemoteAddr())

	allClientConnections = append(allClientConnections, clientConnection{username: username, conn: conn})
	log.Println("Current number of connected clients: ", len(allClientConnections))

	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			log.Println(err)
			return
		}
		if messageType == websocket.BinaryMessage {
			err = conn.WriteMessage(websocket.TextMessage, []byte("server doesn't support binary messages"))
			if err != nil {
				log.Println(err)
			}
		}
		log.Printf("Recieved message: %s", string(message))

		for _, c := range allClientConnections {
			err = c.conn.WriteMessage(websocket.TextMessage, fmt.Appendf(nil, "%s: %s", username, string(message)))
			if err != nil {
				log.Println(err)
			}
		}
	}
}
