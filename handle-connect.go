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

func handleConnect(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.Close()
	fmt.Printf("Connection from %v\n", conn.RemoteAddr())
	allClientConnections = append(allClientConnections, conn)
	fmt.Println("Current number of connected clients: ", len(allClientConnections))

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
			err = c.WriteMessage(websocket.TextMessage, message)
			if err != nil {
				log.Println(err)
			}
		}
	}
}
